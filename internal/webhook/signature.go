package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
)

var ErrInvalidSignature = errors.New("webhook signature verification failed")

// VerifySignature validates the X-Hub-Signature-256 header against the payload.
// The header value must be in the format "sha256=<hex-digest>".
func VerifySignature(payload []byte, signatureHeader string, secret []byte) error {
	if signatureHeader == "" {
		return ErrInvalidSignature
	}

	sigHex, found := strings.CutPrefix(signatureHeader, "sha256=")
	if !found {
		return ErrInvalidSignature
	}

	sigBytes, err := hex.DecodeString(sigHex)
	if err != nil {
		return ErrInvalidSignature
	}

	mac := hmac.New(sha256.New, secret)
	mac.Write(payload)
	expected := mac.Sum(nil)

	if !hmac.Equal(sigBytes, expected) {
		return ErrInvalidSignature
	}

	return nil
}
