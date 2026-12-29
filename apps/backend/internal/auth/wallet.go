package auth

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const walletChallengeLifetime = 5 * time.Minute

type walletProvider struct {
	methodInfo
	chainID int // EVM chain, or 0 for Solana
}

// identityProvider is the name wallets are stored under. One EVM address is one account,
// whichever wallet app signs for it.
func (p walletProvider) identityProvider() string {
	if p.chainID == 0 {
		return "solana"
	}
	return "ethereum"
}

var walletProviders = []walletProvider{
	{methodInfo{"base", "Base"}, 8453},
	{methodInfo{"coinbase_wallet", "Coinbase Wallet"}, 8453},
	{methodInfo{"metamask", "MetaMask"}, 1},
	{methodInfo{"okx_wallet", "OKX Wallet"}, 1},
	{methodInfo{"solana", "Solana"}, 0},
}

func loadWallets() ([]walletProvider, error) {
	wanted := map[string]bool{}
	for _, id := range strings.Split(env("WALLET_PROVIDERS"), ",") {
		if id = strings.TrimSpace(id); id != "" {
			wanted[id] = true
		}
	}
	var out []walletProvider
	for _, p := range walletProviders {
		if wanted[p.ID] {
			out = append(out, p)
			delete(wanted, p.ID)
		}
	}
	for id := range wanted {
		return nil, fmt.Errorf("WALLET_PROVIDERS has an unknown wallet %q", id)
	}
	return out, nil
}

type walletChallengeRequest struct {
	Wallet  string `json:"wallet"`
	Address string `json:"address"`
}

type walletVerifyRequest struct {
	ChallengeID string `json:"challenge_id"`
	// Hexadecimal for EVM wallets, base64 for Solana.
	Signature string `json:"signature"`
}

// createWalletChallenge returns a message in the Sign-In with Ethereum (EIP-4361) or Sign-In with
// Solana format. The server keeps the message, so only the exact text it wrote can be signed.
func (a *App) createWalletChallenge(w http.ResponseWriter, r *http.Request) {
	var in walletChallengeRequest
	if !decode(w, r, &in) {
		return
	}
	var provider *walletProvider
	for _, p := range a.methods.wallets {
		if p.ID == in.Wallet {
			provider = &p
		}
	}
	if provider == nil {
		writeJSON(w, 404, message{"wallet is not enabled"})
		return
	}
	address, chain, kind := "", "mainnet", "Solana"
	var err error
	if provider.chainID == 0 {
		address = strings.TrimSpace(in.Address)
		_, err = solanaKey(address)
	} else {
		address, err = checksumAddress(in.Address)
		chain, kind = fmt.Sprint(provider.chainID), "Ethereum"
	}
	if err != nil {
		writeJSON(w, 400, message{"valid wallet address required"})
		return
	}
	origin, err := url.Parse(a.origin)
	if err != nil {
		writeJSON(w, 500, message{"internal error"})
		return
	}
	id, now := newID(), time.Now().UTC().Truncate(time.Second)
	expires := now.Add(walletChallengeLifetime)
	text := fmt.Sprintf("%s wants you to sign in with your %s account:\n%s\n\nSign in to your account. This does not cost anything or move any funds.\n\nURI: %s\nVersion: 1\nChain ID: %s\nNonce: %s\nIssued At: %s\nExpiration Time: %s",
		origin.Host, kind, address, a.origin, chain, strings.ReplaceAll(id, "-", ""), now.Format(time.RFC3339), expires.Format(time.RFC3339))
	if _, err = a.db.ExecContext(r.Context(), `INSERT INTO wallet_challenges(id,provider,address,message,expires_at) VALUES($1,$2,$3,$4,$5)`, id, provider.identityProvider(), address, text, expires); err != nil {
		a.log.Error("store wallet challenge", "error", err)
		writeJSON(w, 500, message{"internal error"})
		return
	}
	writeJSON(w, 201, map[string]string{"challenge_id": id, "message": text})
}

func (a *App) verifyWallet(w http.ResponseWriter, r *http.Request) {
	var in walletVerifyRequest
	if !decode(w, r, &in) {
		return
	}
	if !validID(in.ChallengeID) || len(in.Signature) > 64<<10 {
		writeJSON(w, 400, message{"invalid or expired wallet sign-in"})
		return
	}
	var provider, address, text string
	// Deleting first makes every challenge single-use, also after a wrong signature.
	err := a.db.QueryRowContext(r.Context(), `DELETE FROM wallet_challenges WHERE id=$1 AND expires_at>now() RETURNING provider,address,message`, in.ChallengeID).Scan(&provider, &address, &text)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, 400, message{"invalid or expired wallet sign-in"})
		return
	}
	if err != nil {
		a.log.Error("read wallet challenge", "error", err)
		writeJSON(w, 500, message{"internal error"})
		return
	}
	var valid bool
	if provider == "solana" {
		key, e := solanaKey(address)
		signature, e2 := base64.StdEncoding.DecodeString(in.Signature)
		valid = e == nil && e2 == nil && ed25519.Verify(key, []byte(text), signature)
	} else if signature, e := hex.DecodeString(strings.TrimPrefix(in.Signature, "0x")); e == nil {
		if valid, err = a.verifyEVMSignature(r.Context(), address, text, signature); err != nil {
			a.log.Error("check smart wallet signature", "error", err)
			writeJSON(w, 503, message{"wallet signature could not be checked; try again"})
			return
		}
	}
	if !valid {
		writeJSON(w, 401, message{"invalid wallet signature"})
		return
	}
	a.signInExternal(w, r, provider, externalProfile{subject: address})
}

const base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

// solanaKey decodes a Solana address, which is a base58 Ed25519 public key.
func solanaKey(address string) (ed25519.PublicKey, error) {
	if len(address) < 32 || len(address) > 44 {
		return nil, errors.New("invalid Solana address")
	}
	value, leading := new(big.Int), 0
	for i, c := range address {
		digit := strings.IndexRune(base58Alphabet, c)
		if digit < 0 {
			return nil, errors.New("invalid Solana address")
		}
		if digit == 0 && leading == i {
			leading++
		}
		value.Mul(value, big.NewInt(58)).Add(value, big.NewInt(int64(digit)))
	}
	key := append(make([]byte, leading), value.Bytes()...)
	if len(key) != ed25519.PublicKeySize {
		return nil, errors.New("invalid Solana address")
	}
	return key, nil
}

var evmAddress = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)

// checksumAddress returns an EVM address with the mixed case that EIP-55 defines.
func checksumAddress(address string) (string, error) {
	address = strings.TrimSpace(address)
	if !evmAddress.MatchString(address) {
		return "", errors.New("invalid address")
	}
	lower := strings.ToLower(address[2:])
	digest := hex.EncodeToString(keccak([]byte(lower)))
	out := []byte(lower)
	for i := range out {
		if out[i] >= 'a' && digest[i] >= '8' {
			out[i] -= 'a' - 'A'
		}
	}
	return "0x" + string(out), nil
}

// verifyEVMSignature accepts signatures from key-based wallets and, when BASE_RPC_URL is set,
// from smart contract wallets on Base.
func (a *App) verifyEVMSignature(ctx context.Context, address, text string, signature []byte) (bool, error) {
	digest := keccak(fmt.Appendf(nil, "\x19Ethereum Signed Message:\n%d%s", len(text), text))
	if signer, ok := recoverSigner(digest, signature); ok && signer == address {
		return true, nil
	}
	if a.methods.baseRPC == "" {
		return false, nil
	}
	return a.verifyContractSignature(ctx, address, digest, signature)
}
