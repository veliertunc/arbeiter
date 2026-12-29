package auth

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"

	"github.com/decred/dcrd/dcrec/secp256k1/v4/ecdsa"
	"golang.org/x/crypto/sha3"
)

func keccak(data []byte) []byte {
	h := sha3.NewLegacyKeccak256()
	h.Write(data)
	return h.Sum(nil)
}

// recoverSigner returns the address whose key made a 65-byte r‖s‖v signature.
func recoverSigner(digest, signature []byte) (string, bool) {
	if len(signature) != 65 {
		return "", false
	}
	v := signature[64]
	if v < 27 {
		v += 27
	}
	if v != 27 && v != 28 {
		return "", false
	}
	key, _, err := ecdsa.RecoverCompact(append([]byte{v}, signature[:64]...), digest)
	if err != nil {
		return "", false
	}
	address, err := checksumAddress("0x" + hex.EncodeToString(keccak(key.SerializeUncompressed()[1:])[12:]))
	return address, err == nil
}

// multicall3 is deployed at this address on Base and most other EVM chains.
const multicall3 = "0xcA11bde05977b3631167028862bE2a173976CA11"

var (
	isValidSignature = []byte{0x16, 0x26, 0xba, 0x7e} // isValidSignature(bytes32,bytes), also its success value
	aggregate3       = []byte{0x82, 0xad, 0x56, 0xcb} // aggregate3((address,bool,bytes)[])
	erc6492Suffix    = bytes.Repeat([]byte{0x64, 0x92}, 16)
)

// verifyContractSignature asks a smart contract wallet on Base whether it accepts a signature
// (ERC-1271). Wallets that are not deployed yet wrap the signature with the call that deploys them
// (ERC-6492); that call and the check then run together in one simulation that changes nothing.
func (a *App) verifyContractSignature(ctx context.Context, address string, digest, signature []byte) (bool, error) {
	wallet, err := hex.DecodeString(address[2:])
	if err != nil {
		return false, err
	}
	if !bytes.HasSuffix(signature, erc6492Suffix) {
		result, err := a.ethCall(ctx, address, signatureCheck(digest, signature))
		return err == nil && accepted(result), err
	}
	wrapped := signature[:len(signature)-32]
	factory, ok := abiWord(wrapped, 0)
	if !ok {
		return false, nil
	}
	deploy, ok := abiBytes(wrapped, 0, 32)
	if !ok {
		return false, nil
	}
	inner, ok := abiBytes(wrapped, 0, 64)
	if !ok {
		return false, nil
	}
	result, err := a.ethCall(ctx, multicall3, encodeAggregate3([]contractCall{{factory[12:], deploy}, {wallet, signatureCheck(digest, inner)}}))
	if err != nil {
		return false, err
	}
	// The result is an array of (bool success, bytes data); the second entry is the check.
	list, ok := abiOffset(result, 0, 0)
	if !ok {
		return false, nil
	}
	entry, ok := abiOffset(result, list+32, 32)
	if !ok {
		return false, nil
	}
	data, ok := abiBytes(result, entry, 32)
	success, ok2 := abiWord(result, entry)
	return ok && ok2 && success[31] == 1 && accepted(data), nil
}

func accepted(result []byte) bool {
	return len(result) >= 32 && bytes.Equal(result[:32], append(bytes.Clone(isValidSignature), make([]byte, 28)...))
}

func signatureCheck(digest, signature []byte) []byte {
	return joinBytes(isValidSignature, digest, abiInt(64), abiEncodeBytes(signature))
}

type contractCall struct{ target, data []byte }

func encodeAggregate3(calls []contractCall) []byte {
	var offsets, entries []byte
	for _, call := range calls {
		offsets = append(offsets, abiInt(32*len(calls)+len(entries))...)
		entries = append(entries, joinBytes(make([]byte, 12), call.target, abiInt(1), abiInt(96), abiEncodeBytes(call.data))...)
	}
	return joinBytes(aggregate3, abiInt(32), abiInt(len(calls)), offsets, entries)
}

func joinBytes(parts ...[]byte) []byte { return bytes.Join(parts, nil) }

func abiInt(n int) []byte { return binary.BigEndian.AppendUint64(make([]byte, 24, 32), uint64(n)) }

func abiEncodeBytes(data []byte) []byte {
	return joinBytes(abiInt(len(data)), data, make([]byte, (32-len(data)%32)%32))
}

func abiWord(data []byte, at int) ([]byte, bool) {
	if at < 0 || at > len(data)-32 {
		return nil, false
	}
	return data[at : at+32], true
}

// abiOffset follows the pointer stored at base+slot, which is relative to base.
func abiOffset(data []byte, base, slot int) (int, bool) {
	word, ok := abiWord(data, base+slot)
	if !ok || !bytes.Equal(word[:28], make([]byte, 28)) {
		return 0, false
	}
	offset := int64(binary.BigEndian.Uint32(word[28:]))
	if offset > int64(len(data)) {
		return 0, false
	}
	return base + int(offset), true
}

func abiBytes(data []byte, base, slot int) ([]byte, bool) {
	start, ok := abiOffset(data, base, slot)
	if !ok {
		return nil, false
	}
	size, ok := abiOffset(data, start, 0)
	if !ok || size > len(data)-32 {
		return nil, false
	}
	return data[start+32 : size+32], true
}

func (a *App) ethCall(ctx context.Context, to string, data []byte) ([]byte, error) {
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "eth_call", "params": []any{map[string]string{"to": to, "data": "0x" + hex.EncodeToString(data)}, "latest"}})
	req, err := newRequest(ctx, "POST", a.methods.baseRPC, "application/json", string(body))
	if err != nil {
		return nil, err
	}
	res, err := a.fetchJSON(req)
	if err != nil {
		return nil, err
	}
	if failure := res.object("error"); failure != nil {
		// A wallet rejects a bad signature by reverting, which is an answer rather than an outage.
		if failure.text("code") == "3" || strings.Contains(failure.text("message"), "revert") {
			return nil, nil
		}
		return nil, errors.New("Base RPC error " + failure.text("code"))
	}
	return hex.DecodeString(strings.TrimPrefix(res.text("result"), "0x"))
}
