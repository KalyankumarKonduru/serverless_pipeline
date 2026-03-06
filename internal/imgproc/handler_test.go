package imgproc

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	appevent "github.com/kalyankumarkonduru/serverless-pipeline/internal/events"
)

type mockStore struct {
	putErr    error
	lastEvent *appevent.NormalizedEvent
}

func (m *mockStore) PutEvent(_ context.Context, event *appevent.NormalizedEvent) error {
	m.lastEvent = event
	return m.putErr
}

type mockS3Client struct {
	data []byte
	err  error
}

func (m *mockS3Client) GetObject(_ context.Context, _ *s3.GetObjectInput, _ ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
	if m.err != nil {
		return nil, m.err
	}
	ct := "image/png"
	return &s3.GetObjectOutput{
		Body:        io.NopCloser(bytes.NewReader(m.data)),
		ContentType: &ct,
	}, nil
}

func makeS3Event(bucket, key string, size int64) events.S3Event {
	return events.S3Event{
		Records: []events.S3EventRecord{
			{
				S3: events.S3Entity{
					Bucket: events.S3Bucket{Name: bucket},
					Object: events.S3Object{Key: key, Size: size},
				},
			},
		},
	}
}

func TestHandleS3Event_Success(t *testing.T) {
	imgData := createTestPNG(200, 100)
	ms := &mockStore{}
	s3c := &mockS3Client{data: imgData}
	h := NewHandler(ms, s3c)

	err := h.HandleS3Event(context.Background(), makeS3Event("my-bucket", "uploads/photo.png", int64(len(imgData))))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if ms.lastEvent == nil {
		t.Fatal("expected event to be stored")
	}
	if ms.lastEvent.EventType != "IMAGE_META" {
		t.Errorf("expected IMAGE_META, got %s", ms.lastEvent.EventType)
	}
	if ms.lastEvent.Data["width"] != "200" {
		t.Errorf("expected width 200, got %s", ms.lastEvent.Data["width"])
	}
	if ms.lastEvent.Data["height"] != "100" {
		t.Errorf("expected height 100, got %s", ms.lastEvent.Data["height"])
	}
	if ms.lastEvent.Data["format"] != "png" {
		t.Errorf("expected format png, got %s", ms.lastEvent.Data["format"])
	}
	if ms.lastEvent.Data["sha256"] == "" {
		t.Error("expected non-empty sha256")
	}
}

func TestHandleS3Event_S3Error(t *testing.T) {
	ms := &mockStore{}
	s3c := &mockS3Client{err: errors.New("access denied")}
	h := NewHandler(ms, s3c)

	err := h.HandleS3Event(context.Background(), makeS3Event("my-bucket", "uploads/photo.png", 1024))
	if err == nil {
		t.Fatal("expected error for S3 failure")
	}
}

func TestHandleS3Event_InvalidImage(t *testing.T) {
	ms := &mockStore{}
	s3c := &mockS3Client{data: []byte("not an image")}
	h := NewHandler(ms, s3c)

	err := h.HandleS3Event(context.Background(), makeS3Event("my-bucket", "uploads/bad.txt", 12))
	if err == nil {
		t.Fatal("expected error for invalid image")
	}
}

func TestHandleS3Event_StoreError(t *testing.T) {
	imgData := createTestPNG(10, 10)
	ms := &mockStore{putErr: errors.New("dynamo unavailable")}
	s3c := &mockS3Client{data: imgData}
	h := NewHandler(ms, s3c)

	err := h.HandleS3Event(context.Background(), makeS3Event("my-bucket", "uploads/photo.png", int64(len(imgData))))
	if err == nil {
		t.Fatal("expected error for store failure")
	}
}
