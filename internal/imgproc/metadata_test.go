package imgproc

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func createTestPNG(width, height int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func createTestJPEG(width, height int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: 0, G: 0, B: 255, A: 255})
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80})
	return buf.Bytes()
}

func TestExtractMetadata_PNG(t *testing.T) {
	data := createTestPNG(100, 50)
	r := bytes.NewReader(data)

	meta, err := ExtractMetadata(r, "test-bucket", "uploads/test.png", "image/png", int64(len(data)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if meta.Width != 100 {
		t.Errorf("expected width 100, got %d", meta.Width)
	}
	if meta.Height != 50 {
		t.Errorf("expected height 50, got %d", meta.Height)
	}
	if meta.Format != "png" {
		t.Errorf("expected format png, got %s", meta.Format)
	}
	if meta.SHA256 == "" {
		t.Error("expected non-empty SHA256 hash")
	}
	if meta.Bucket != "test-bucket" {
		t.Errorf("expected bucket test-bucket, got %s", meta.Bucket)
	}
	if meta.Key != "uploads/test.png" {
		t.Errorf("expected key uploads/test.png, got %s", meta.Key)
	}
	if meta.SizeBytes != int64(len(data)) {
		t.Errorf("expected size %d, got %d", len(data), meta.SizeBytes)
	}
}

func TestExtractMetadata_JPEG(t *testing.T) {
	data := createTestJPEG(640, 480)
	r := bytes.NewReader(data)

	meta, err := ExtractMetadata(r, "img-bucket", "photos/pic.jpg", "image/jpeg", int64(len(data)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if meta.Width != 640 {
		t.Errorf("expected width 640, got %d", meta.Width)
	}
	if meta.Height != 480 {
		t.Errorf("expected height 480, got %d", meta.Height)
	}
	if meta.Format != "jpeg" {
		t.Errorf("expected format jpeg, got %s", meta.Format)
	}
}

func TestExtractMetadata_ConsistentHash(t *testing.T) {
	data := createTestPNG(10, 10)

	meta1, _ := ExtractMetadata(bytes.NewReader(data), "b", "k", "image/png", int64(len(data)))
	meta2, _ := ExtractMetadata(bytes.NewReader(data), "b", "k", "image/png", int64(len(data)))

	if meta1.SHA256 != meta2.SHA256 {
		t.Errorf("same input produced different hashes: %s vs %s", meta1.SHA256, meta2.SHA256)
	}
}

func TestExtractMetadata_InvalidImage(t *testing.T) {
	data := []byte("this is not an image")
	r := bytes.NewReader(data)

	_, err := ExtractMetadata(r, "b", "k", "text/plain", int64(len(data)))
	if err == nil {
		t.Error("expected error for invalid image data")
	}
}
