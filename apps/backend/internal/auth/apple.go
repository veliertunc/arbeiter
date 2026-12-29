package auth

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"time"
)

// appleKey signs the short-lived client secret that Apple expects instead of a fixed one.
type appleKey struct {
	teamID, keyID string
	key           *ecdsa.PrivateKey
}

func loadAppleKey(prefix string) (*appleKey, error) {
	teamID, keyID, raw := env(prefix+"TEAM_ID"), env(prefix+"KEY_ID"), env(prefix+"PRIVATE_KEY")
	if teamID == "" && keyID == "" && raw == "" {
		return nil, nil
	}
	if teamID == "" || keyID == "" || raw == "" {
		return nil, fmt.Errorf("%[1]sTEAM_ID, %[1]sKEY_ID, and %[1]sPRIVATE_KEY must be set together", prefix)
	}
	// Environment files usually hold the key on one line with \n in place of line breaks.
	block, _ := pem.Decode([]byte(strings.ReplaceAll(raw, `\n`, "\n")))
	if block == nil {
		return nil, fmt.Errorf("%sPRIVATE_KEY must be the PEM contents of the .p8 file", prefix)
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	key, ok := parsed.(*ecdsa.PrivateKey)
	if err != nil || !ok || key.Curve.Params().BitSize != 256 {
		return nil, fmt.Errorf("%sPRIVATE_KEY must be a P-256 key", prefix)
	}
	return &appleKey{teamID: teamID, keyID: keyID, key: key}, nil
}

func (k *appleKey) clientSecret(clientID string, now time.Time) (string, error) {
	header, _ := json.Marshal(map[string]string{"alg": "ES256", "kid": k.keyID})
	claims, _ := json.Marshal(map[string]any{"iss": k.teamID, "iat": now.Unix(), "exp": now.Add(5 * time.Minute).Unix(), "aud": "https://appleid.apple.com", "sub": clientID})
	signed := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(claims)
	digest := sha256.Sum256([]byte(signed))
	r, s, err := ecdsa.Sign(rand.Reader, k.key, digest[:])
	if err != nil {
		return "", err
	}
	signature := make([]byte, 64)
	r.FillBytes(signature[:32])
	s.FillBytes(signature[32:])
	return signed + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

// idTokenProfile reads an ID token that came straight from the provider's token endpoint. TLS
// authenticates the sender there, so OpenID Connect Core 3.1.3.7 lets the signature go unchecked.
// Never pass it a token that arrived through the browser.
func idTokenProfile(token, issuer, clientID, nonce string, now time.Time) (externalProfile, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return externalProfile{}, errors.New("malformed ID token")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return externalProfile{}, errors.New("malformed ID token")
	}
	claims := jsonObject{}
	if err = json.Unmarshal(payload, &claims); err != nil {
		return externalProfile{}, errors.New("malformed ID token")
	}
	expires, _ := claims["exp"].(float64)
	if claims.text("iss") != issuer || claims.text("aud") != clientID || claims.text("nonce") != nonce || now.Unix() >= int64(expires) {
		return externalProfile{}, errors.New("ID token was not issued for this sign-in")
	}
	return oidcProfile(claims), nil
}

// appleName reads the name Apple sends beside the first callback only. It is not signed, so it
// must never be used for anything but display.
func appleName(raw string) string {
	var user struct {
		Name struct {
			First string `json:"firstName"`
			Last  string `json:"lastName"`
		} `json:"name"`
	}
	if json.Unmarshal([]byte(raw), &user) != nil {
		return ""
	}
	return strings.TrimSpace(user.Name.First + " " + user.Name.Last)
}
