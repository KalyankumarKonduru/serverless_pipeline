package imgproc

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	appevent "github.com/kalyankumarkonduru/serverless-pipeline/internal/events"
	"github.com/kalyankumarkonduru/serverless-pipeline/internal/store"
)

// S3Getter abstracts the S3 GetObject call for testability.
type S3Getter interface {
	GetObject(ctx context.Context, input *s3.GetObjectInput, opts ...func(*s3.Options)) (*s3.GetObjectOutput, error)
}

// Handler processes S3 event notifications for uploaded images.
type Handler struct {
	store    store.EventStore
	s3Client S3Getter
}

// NewHandler creates an image processing handler.
func NewHandler(s store.EventStore, s3Client S3Getter) *Handler {
	return &Handler{store: s, s3Client: s3Client}
}

// HandleS3Event processes S3 object-created notifications.
func (h *Handler) HandleS3Event(ctx context.Context, event events.S3Event) error {
	var errs []error

	for _, record := range event.Records {
		bucket := record.S3.Bucket.Name
		key := record.S3.Object.Key
		size := record.S3.Object.Size

		logger := slog.With("bucket", bucket, "key", key)

		out, err := h.s3Client.GetObject(ctx, &s3.GetObjectInput{
			Bucket: &bucket,
			Key:    &key,
		})
		if err != nil {
			logger.Error("failed to get S3 object", "error", err)
			errs = append(errs, fmt.Errorf("get object %s/%s: %w", bucket, key, err))
			continue
		}
		defer out.Body.Close()

		contentType := ""
		if out.ContentType != nil {
			contentType = *out.ContentType
		}

		meta, err := ExtractMetadata(out.Body, bucket, key, contentType, size)
		if err != nil {
			logger.Error("failed to extract metadata", "error", err)
			errs = append(errs, fmt.Errorf("extract metadata %s/%s: %w", bucket, key, err))
			continue
		}

		now := time.Now().UTC()
		pk, sk := store.ImageKey(bucket, key, now)
		gsi1pk, gsi1sk := store.ImageGSI1(now)

		normalized := &appevent.NormalizedEvent{
			PK:        pk,
			SK:        sk,
			EventType: "IMAGE_META",
			GSI1PK:    gsi1pk,
			GSI1SK:    gsi1sk,
			TTL:       store.ImageTTL(now),
			Data: map[string]string{
				"bucket":       meta.Bucket,
				"key":          meta.Key,
				"content_type": meta.ContentType,
				"size_bytes":   fmt.Sprintf("%d", meta.SizeBytes),
				"width":        fmt.Sprintf("%d", meta.Width),
				"height":       fmt.Sprintf("%d", meta.Height),
				"format":       meta.Format,
				"sha256":       meta.SHA256,
			},
			CreatedAt: now,
		}

		if err := h.store.PutEvent(ctx, normalized); err != nil {
			logger.Error("failed to store metadata", "error", err)
			errs = append(errs, fmt.Errorf("store metadata %s/%s: %w", bucket, key, err))
			continue
		}

		logger.Info("image metadata processed",
			"format", meta.Format,
			"dimensions", fmt.Sprintf("%dx%d", meta.Width, meta.Height),
		)
	}

	if len(errs) > 0 {
		return fmt.Errorf("processing errors: %v", errs)
	}
	return nil
}
