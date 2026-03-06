package webhook

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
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

func makeRequest(body, secret string) events.APIGatewayProxyRequest {
	sig := computeSignature([]byte(body), []byte(secret))
	return events.APIGatewayProxyRequest{
		Body: body,
		Headers: map[string]string{
			"x-hub-signature-256": sig,
			"x-github-event":     "push",
			"x-github-delivery":  "test-delivery-123",
		},
		RequestContext: events.APIGatewayProxyRequestContext{
			RequestID: "req-123",
		},
	}
}

func TestHandleRequest_ValidPush(t *testing.T) {
	ms := &mockStore{}
	h := NewHandler(ms, []byte("test-secret"))

	body := `{
		"ref": "refs/heads/main",
		"repository": {"full_name": "octocat/hello-world"},
		"sender": {"login": "octocat"},
		"commits": [{}, {}]
	}`
	req := makeRequest(body, "test-secret")

	resp, err := h.HandleRequest(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", resp.StatusCode, resp.Body)
	}
	if ms.lastEvent == nil {
		t.Fatal("expected event to be stored")
	}
	if ms.lastEvent.Data["github_event"] != "push" {
		t.Errorf("expected push event, got %s", ms.lastEvent.Data["github_event"])
	}
	if ms.lastEvent.Data["commits_count"] != "2" {
		t.Errorf("expected 2 commits, got %s", ms.lastEvent.Data["commits_count"])
	}
	if ms.lastEvent.Data["repo"] != "octocat/hello-world" {
		t.Errorf("expected octocat/hello-world, got %s", ms.lastEvent.Data["repo"])
	}
}

func TestHandleRequest_ValidPR(t *testing.T) {
	ms := &mockStore{}
	h := NewHandler(ms, []byte("test-secret"))

	body := `{
		"action": "opened",
		"number": 42,
		"pull_request": {"title": "Fix bug"},
		"repository": {"full_name": "octocat/hello-world"},
		"sender": {"login": "octocat"}
	}`
	req := makeRequest(body, "test-secret")
	req.Headers["x-github-event"] = "pull_request"

	resp, err := h.HandleRequest(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
	if ms.lastEvent.Data["pr_number"] != "42" {
		t.Errorf("expected PR #42, got %s", ms.lastEvent.Data["pr_number"])
	}
	if ms.lastEvent.Data["action"] != "opened" {
		t.Errorf("expected action opened, got %s", ms.lastEvent.Data["action"])
	}
}

func TestHandleRequest_InvalidSignature(t *testing.T) {
	ms := &mockStore{}
	h := NewHandler(ms, []byte("test-secret"))

	req := makeRequest(`{"test": true}`, "wrong-secret")

	resp, err := h.HandleRequest(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func TestHandleRequest_MissingHeaders(t *testing.T) {
	ms := &mockStore{}
	h := NewHandler(ms, []byte("test-secret"))

	body := `{"test": true}`
	sig := computeSignature([]byte(body), []byte("test-secret"))
	req := events.APIGatewayProxyRequest{
		Body: body,
		Headers: map[string]string{
			"x-hub-signature-256": sig,
		},
		RequestContext: events.APIGatewayProxyRequestContext{
			RequestID: "req-123",
		},
	}

	resp, err := h.HandleRequest(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestHandleRequest_StoreError(t *testing.T) {
	ms := &mockStore{putErr: errors.New("dynamo unavailable")}
	h := NewHandler(ms, []byte("test-secret"))

	body := `{
		"ref": "refs/heads/main",
		"repository": {"full_name": "octocat/hello-world"},
		"sender": {"login": "octocat"}
	}`
	req := makeRequest(body, "test-secret")

	resp, err := h.HandleRequest(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", resp.StatusCode)
	}
}
