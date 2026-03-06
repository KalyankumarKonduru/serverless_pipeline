package events

import "time"

// NormalizedEvent is the canonical event structure persisted to DynamoDB.
type NormalizedEvent struct {
	PK        string            `dynamodbav:"PK"`
	SK        string            `dynamodbav:"SK"`
	EventType string            `dynamodbav:"EventType"`
	GSI1PK    string            `dynamodbav:"GSI1PK"`
	GSI1SK    string            `dynamodbav:"GSI1SK"`
	TTL       int64             `dynamodbav:"TTL"`
	Data      map[string]string `dynamodbav:"Data"`
	CreatedAt time.Time         `dynamodbav:"CreatedAt,unixtime"`
}

// ImageMetadata holds extracted image properties.
type ImageMetadata struct {
	Bucket      string `json:"bucket" dynamodbav:"Bucket"`
	Key         string `json:"key" dynamodbav:"Key"`
	ContentType string `json:"content_type" dynamodbav:"ContentType"`
	SizeBytes   int64  `json:"size_bytes" dynamodbav:"SizeBytes"`
	Width       int    `json:"width" dynamodbav:"Width"`
	Height      int    `json:"height" dynamodbav:"Height"`
	Format      string `json:"format" dynamodbav:"Format"`
	SHA256      string `json:"sha256" dynamodbav:"SHA256"`
}
