package imgproc

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"

	appevent "github.com/kalyankumarkonduru/serverless-pipeline/internal/events"
)

// ExtractMetadata reads an image and returns its dimensions, format, and hash.
// It uses a TeeReader to simultaneously hash and decode the image without
// loading the full image into memory twice.
func ExtractMetadata(r io.Reader, bucket, key, contentType string, sizeBytes int64) (*appevent.ImageMetadata, error) {
	hasher := sha256.New()
	tee := io.TeeReader(r, hasher)

	cfg, format, err := image.DecodeConfig(tee)
	if err != nil {
		return nil, fmt.Errorf("decode image config: %w", err)
	}

	// Drain remaining bytes so the hash covers the entire file.
	if _, err := io.Copy(io.Discard, tee); err != nil {
		return nil, fmt.Errorf("read remaining bytes: %w", err)
	}

	return &appevent.ImageMetadata{
		Bucket:      bucket,
		Key:         key,
		ContentType: contentType,
		SizeBytes:   sizeBytes,
		Width:       cfg.Width,
		Height:      cfg.Height,
		Format:      format,
		SHA256:      hex.EncodeToString(hasher.Sum(nil)),
	}, nil
}
