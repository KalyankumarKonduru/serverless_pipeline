package store

import (
	"fmt"
	"time"
)

const (
	webhookTTLDays = 30
	imageTTLDays   = 90
)

// WebhookKey builds a DynamoDB key pair for a webhook event.
func WebhookKey(deliveryID string, ts time.Time) (pk, sk string) {
	pk = fmt.Sprintf("WEBHOOK#%s", deliveryID)
	sk = fmt.Sprintf("EVENT#%s", ts.UTC().Format(time.RFC3339))
	return
}

// ImageKey builds a DynamoDB key pair for image metadata.
func ImageKey(bucket, key string, ts time.Time) (pk, sk string) {
	pk = fmt.Sprintf("IMAGE#%s/%s", bucket, key)
	sk = fmt.Sprintf("META#%s", ts.UTC().Format(time.RFC3339))
	return
}

// WebhookGSI1 builds GSI1 keys for querying webhooks by repository.
func WebhookGSI1(repo string, ts time.Time) (gsi1pk, gsi1sk string) {
	gsi1pk = fmt.Sprintf("REPO#%s", repo)
	gsi1sk = ts.UTC().Format(time.RFC3339)
	return
}

// ImageGSI1 builds GSI1 keys for listing all image metadata.
func ImageGSI1(ts time.Time) (gsi1pk, gsi1sk string) {
	gsi1pk = "IMAGE_META"
	gsi1sk = ts.UTC().Format(time.RFC3339)
	return
}

// WebhookTTL returns the TTL epoch for a webhook event.
func WebhookTTL(ts time.Time) int64 {
	return ts.Add(webhookTTLDays * 24 * time.Hour).Unix()
}

// ImageTTL returns the TTL epoch for image metadata.
func ImageTTL(ts time.Time) int64 {
	return ts.Add(imageTTLDays * 24 * time.Hour).Unix()
}
