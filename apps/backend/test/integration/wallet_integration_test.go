package integration

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"github.com/decred/dcrd/dcrec/secp256k1/v4/ecdsa"
	"golang.org/x/crypto/sha3"
)

func keccak(data []byte) []byte {
	h := sha3.NewLegacyKeccak256()
	h.Write(data)
	return h.Sum(nil)
}

func evmAddressOf(key *secp256k1.PrivateKey) string {
	return "0x" + hex.EncodeToString(keccak(key.PubKey().SerializeUncompressed()[1:])[12:])
}

func personalSign(key *secp256k1.PrivateKey, text string) string {
	compact := ecdsa.SignCompact(key, keccak(fmt.Appendf(nil, "\x19Ethereum Signed Message:\n%d%s", len(text), text)), false)
	return "0x" + hex.EncodeToString(append(compact[1:], compact[0]))
}

func base58(data []byte) string {
	const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	value, digit, out := new(big.Int).SetBytes(data), new(big.Int), ""
	for value.Sign() > 0 {
		value.DivMod(value, big.NewInt(58), digit)
		out = string(alphabet[digit.Int64()]) + out
	}
	for _, b := range data {
		if b != 0 {
			break
		}
		out = "1" + out
	}
	return out
}

func challenge(t *testing.T, server *httptest.Server, wallet, address string) (string, string) {
	t.Helper()
	res := call(t, server, "POST", "/v1/wallet/challenge", jsonBody("wallet", wallet, "address", address))
	expect(t, "challenge", res, 201)
	body := object(t, res)
	return body["challenge_id"].(string), body["message"].(string)
}

func verifyWallet(t *testing.T, server *httptest.Server, id, signature string) apiResponse {
	t.Helper()
	return call(t, server, "POST", "/v1/wallet/verify", jsonBody("challenge_id", id, "signature", signature))
}

func TestWalletSignIn(t *testing.T) {
	settings := map[string]string{"WALLET_PROVIDERS": "metamask, okx_wallet,coinbase_wallet,solana"}
	withConfiguredApp(t, settings, nil, func(t *testing.T, db *sql.DB, server *httptest.Server) {
		key, _ := secp256k1.GeneratePrivateKey()
		stranger, _ := secp256k1.GeneratePrivateKey()
		id, text := challenge(t, server, "metamask", evmAddressOf(key))
		if !strings.HasPrefix(text, "localhost:3000 wants you to sign in with your Ethereum account:\n0x") {
			t.Fatalf("message=%q", text)
		}
		expect(t, "another key", verifyWallet(t, server, id, personalSign(stranger, text)), 401)
		expect(t, "retry after a wrong signature", verifyWallet(t, server, id, personalSign(key, text)), 400)

		id, text = challenge(t, server, "metamask", evmAddressOf(key))
		res := verifyWallet(t, server, id, personalSign(key, text))
		expect(t, "sign up", res, 201)
		first := object(t, res)["id"]
		expect(t, "replay", verifyWallet(t, server, id, personalSign(key, text)), 400)
		id, text = challenge(t, server, "okx_wallet", "0x"+strings.ToUpper(evmAddressOf(key)[2:]))
		res = verifyWallet(t, server, id, personalSign(key, text))
		expect(t, "same address in another wallet app", res, 200)
		if object(t, res)["id"] != first {
			t.Fatal("one address opened two accounts")
		}
		id, text = challenge(t, server, "metamask", evmAddressOf(key))
		if _, err := db.Exec(`UPDATE wallet_challenges SET expires_at=now()-interval '1 second'`); err != nil {
			t.Fatal(err)
		}
		expect(t, "expired", verifyWallet(t, server, id, personalSign(key, text)), 400)

		public, private, _ := ed25519.GenerateKey(rand.Reader)
		id, text = challenge(t, server, "solana", base58(public))
		expect(t, "solana", verifyWallet(t, server, id, base64.StdEncoding.EncodeToString(ed25519.Sign(private, []byte(text)))), 201)
		id, text = challenge(t, server, "solana", base58(public))
		expect(t, "solana with another text", verifyWallet(t, server, id, base64.StdEncoding.EncodeToString(ed25519.Sign(private, []byte(text+" ")))), 401)

		expect(t, "bad address", call(t, server, "POST", "/v1/wallet/challenge", jsonBody("wallet", "metamask", "address", "0x12")), 400)
		expect(t, "bad solana address", call(t, server, "POST", "/v1/wallet/challenge", jsonBody("wallet", "solana", "address", evmAddressOf(key))), 400)
		expect(t, "disabled wallet", call(t, server, "POST", "/v1/wallet/challenge", jsonBody("wallet", "base", "address", evmAddressOf(key))), 404)
		expect(t, "malformed challenge", verifyWallet(t, server, "nope", "0x"), 400)
	})
}

func TestSmartWalletSignIn(t *testing.T) {
	const magic = "1626ba7e00000000000000000000000000000000000000000000000000000000"
	word := func(n int) string { return fmt.Sprintf("%064x", n) }
	var answer, to, data string
	rpc := roundTrip(func(r *http.Request) (*http.Response, error) {
		var body struct {
			Params []json.RawMessage `json:"params"`
		}
		var params struct{ To, Data string }
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		_ = json.Unmarshal(body.Params[0], &params)
		to, data = params.To, params.Data
		return reply(200, answer), nil
	})
	settings := map[string]string{"WALLET_PROVIDERS": "base", "BASE_RPC_URL": "https://rpc.example.test"}
	withConfiguredApp(t, settings, rpc, func(t *testing.T, _ *sql.DB, server *httptest.Server) {
		wallet := "0x00000000000000000000000000000000000000aa"
		attempt := func(signature, result string) int {
			t.Helper()
			answer = result
			id, _ := challenge(t, server, "base", wallet)
			return verifyWallet(t, server, id, signature).status
		}
		result := func(hexData string) string { return `{"result":"0x` + hexData + `"}` }
		deployed := "0x" + strings.Repeat("ab", 100)
		for name, c := range map[string]struct {
			result string
			status int
		}{
			"no contract":    {result(""), 401},
			"rejected":       {result(strings.Repeat("ff", 32)), 401},
			"echoed call":    {result("1626ba7e" + strings.Repeat("11", 60)), 401},
			"reverted":       {`{"error":{"code":3,"message":"execution reverted"}}`, 401},
			"RPC is down":    {`{"error":{"code":-32005,"message":"limit exceeded"}}`, 503},
			"valid contract": {result(magic), 201},
		} {
			if status := attempt(deployed, c.result); status != c.status {
				t.Errorf("%s: status=%d want=%d", name, status, c.status)
			}
		}
		if !strings.EqualFold(to, wallet) || !strings.HasPrefix(data, "0x1626ba7e") {
			t.Fatalf("contract call to %s: %.10s", to, data)
		}

		// ERC-6492: (factory, deployment call, signature) followed by the marker.
		wrapped := "0x" + word(0xbb) + word(96) + word(160) + word(2) + "cafe" + strings.Repeat("0", 60) + word(3) + "010203" + strings.Repeat("0", 58) + strings.Repeat("6492", 16)
		batch := func(second string) string {
			return result(word(32) + word(2) + word(64) + word(160) + word(1) + word(64) + word(0) + word(1) + word(64) + word(32) + second)
		}
		if status := attempt(wrapped, batch(magic)); status != 200 {
			t.Fatalf("wallet that is not deployed: status=%d", status)
		}
		call, _ := hex.DecodeString(data[2:])
		if !strings.EqualFold(to, "0xcA11bde05977b3631167028862bE2a173976CA11") || !bytes.Contains(call, []byte{0xca, 0xfe}) || !bytes.Contains(call, []byte{1, 2, 3}) {
			t.Fatal("the deployment and signature were not sent together")
		}
		if status := attempt(wrapped, batch(strings.Repeat("00", 32))); status != 401 {
			t.Fatalf("rejected by a wallet that is not deployed: status=%d", status)
		}
		// Malformed wrappers and results must fail closed instead of crashing.
		for _, bad := range []string{"0x" + strings.Repeat("6492", 16), "0x" + strings.Repeat("ff", 96) + strings.Repeat("6492", 16), "0x" + word(0) + word(96) + word(96) + strings.Repeat("6492", 16)} {
			if status := attempt(bad, batch(magic)); status != 401 {
				t.Errorf("malformed wrapper: status=%d", status)
			}
		}
		for _, bad := range []string{result(""), result(word(32)), result(strings.Repeat("ff", 320)), result(word(32) + word(2) + word(64) + word(9999))} {
			if status := attempt(wrapped, bad); status != 401 {
				t.Errorf("malformed result: status=%d", status)
			}
		}
	})
}
