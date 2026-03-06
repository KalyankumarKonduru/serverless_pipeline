package webhook

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/aws/aws-lambda-go/events"
	appevent "github.com/kalyankumarkonduru/serverless-pipeline/internal/events"
	"github.com/kalyankumarkonduru/serverless-pipeline/internal/store"
)

// Handler processes GitHub webhook events from API Gateway.
type Handler struct {
	store  store.EventStore
	secret []byte
}

// NewHandler creates a webhook handler with the given store and webhook secret.
func NewHandler(s store.EventStore, secret []byte) *Handler {
	return &Handler{store: s, secret: secret}
}

// HandleRequest processes an API Gateway proxy request containing a GitHub webhook.
func (h *Handler) HandleRequest(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	logger := slog.With("request_id", req.RequestContext.RequestID)

	sig := req.Headers["x-hub-signature-256"]
	if sig == "" {
		sig = req.Headers["X-Hub-Signature-256"]
	}

	if err := VerifySignature([]byte(req.Body), sig, h.secret); err != nil {
		logger.Warn("signature verification failed", "error", err)
		return response(http.StatusUnauthorized, "invalid signature"), nil
	}

	ghEvent := req.Headers["x-github-event"]
	if ghEvent == "" {
		ghEvent = req.Headers["X-GitHub-Event"]
	}

	deliveryID := req.Headers["x-github-delivery"]
	if deliveryID == "" {
		deliveryID = req.Headers["X-GitHub-Delivery"]
	}

	if ghEvent == "" || deliveryID == "" {
		logger.Warn("missing required github headers")
		return response(http.StatusBadRequest, "missing GitHub event headers"), nil
	}

	normalized, err := h.normalize(ghEvent, deliveryID, []byte(req.Body))
	if err != nil {
		logger.Error("failed to normalize event", "error", err, "event_type", ghEvent)
		return response(http.StatusBadRequest, "failed to parse payload"), nil
	}

	if err := h.store.PutEvent(ctx, normalized); err != nil {
		logger.Error("failed to store event", "error", err, "delivery_id", deliveryID)
		return response(http.StatusInternalServerError, "internal error"), nil
	}

	logger.Info("event processed", "event_type", ghEvent, "delivery_id", deliveryID)
	return response(http.StatusOK, "event processed"), nil
}

func (h *Handler) normalize(ghEvent, deliveryID string, body []byte) (*appevent.NormalizedEvent, error) {
	var payload map[string]interface{}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("unmarshal payload: %w", err)
	}

	now := time.Now().UTC()
	pk, sk := store.WebhookKey(deliveryID, now)

	repo := extractRepo(payload)
	gsi1pk, gsi1sk := store.WebhookGSI1(repo, now)

	data := map[string]string{
		"github_event": ghEvent,
		"delivery_id":  deliveryID,
		"repo":         repo,
		"sender":       extractString(payload, "sender", "login"),
	}

	if action, ok := payload["action"].(string); ok {
		data["action"] = action
	}

	switch ghEvent {
	case "push":
		data["ref"] = extractStringDirect(payload, "ref")
		data["commits_count"] = fmt.Sprintf("%d", countCommits(payload))
	case "pull_request":
		data["pr_number"] = fmt.Sprintf("%.0f", extractNumber(payload, "number"))
		data["pr_title"] = extractString(payload, "pull_request", "title")
	case "issues":
		data["issue_number"] = fmt.Sprintf("%.0f", extractNumber(payload, "number"))
		data["issue_title"] = extractString(payload, "issue", "title")
	}

	return &appevent.NormalizedEvent{
		PK:        pk,
		SK:        sk,
		EventType: "WEBHOOK",
		GSI1PK:    gsi1pk,
		GSI1SK:    gsi1sk,
		TTL:       store.WebhookTTL(now),
		Data:      data,
		CreatedAt: now,
	}, nil
}

func extractRepo(payload map[string]interface{}) string {
	repo, ok := payload["repository"].(map[string]interface{})
	if !ok {
		return "unknown"
	}
	fullName, ok := repo["full_name"].(string)
	if !ok {
		return "unknown"
	}
	return fullName
}

func extractString(payload map[string]interface{}, keys ...string) string {
	var current interface{} = payload
	for _, key := range keys {
		m, ok := current.(map[string]interface{})
		if !ok {
			return ""
		}
		current = m[key]
	}
	s, _ := current.(string)
	return s
}

func extractStringDirect(payload map[string]interface{}, key string) string {
	s, _ := payload[key].(string)
	return s
}

func extractNumber(payload map[string]interface{}, key string) float64 {
	n, _ := payload[key].(float64)
	return n
}

func countCommits(payload map[string]interface{}) int {
	commits, ok := payload["commits"].([]interface{})
	if !ok {
		return 0
	}
	return len(commits)
}

func response(statusCode int, message string) events.APIGatewayProxyResponse {
	body, _ := json.Marshal(map[string]string{"message": message})
	return events.APIGatewayProxyResponse{
		StatusCode: statusCode,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(body),
	}
}
