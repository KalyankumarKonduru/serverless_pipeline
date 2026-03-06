package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func computeSignature(payload, secret []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write(payload)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestVerifySignature(t *testing.T) {
	secret := []byte("test-secret")
	payload := []byte(`{"action":"opened","number":1}`)

	tests := []struct {
		name    string
		sig     string
		wantErr bool
	}{
		{
			name:    "valid signature",
			sig:     computeSignature(payload, secret),
			wantErr: false,
		},
		{
			name:    "empty signature header",
			sig:     "",
			wantErr: true,
		},
		{
			name:    "missing sha256 prefix",
			sig:     "abc123",
			wantErr: true,
		},
		{
			name:    "wrong secret",
			sig:     computeSignature(payload, []byte("wrong-secret")),
			wantErr: true,
		},
		{
			name:    "tampered payload",
			sig:     computeSignature([]byte(`{"action":"closed"}`), secret),
			wantErr: true,
		},
		{
			name:    "invalid hex",
			sig:     "sha256=not-hex-data!!",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := VerifySignature(payload, tt.sig, secret)
			if (err != nil) != tt.wantErr {
				t.Errorf("VerifySignature() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
