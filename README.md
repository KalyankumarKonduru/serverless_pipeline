# Serverless Event Processing Pipeline

A serverless event processing pipeline on AWS built with Go, demonstrating webhook ingestion, image metadata extraction, single-table DynamoDB design, and infrastructure as code.

## Architecture

```
                         ┌──────────────┐
GitHub Webhooks ──POST──▶│ API Gateway  │
                         └──────┬───────┘
                                │
                         ┌──────▼───────┐     ┌──────────────┐
                         │   Lambda     │────▶│  DynamoDB    │
                         │  (webhook)   │     │  EventStore  │
                         └──────────────┘     └──────────────┘
                                                     ▲
                         ┌──────────────┐            │
Image Upload ──PUT──────▶│   S3 Bucket  │     ┌──────┴───────┐
                         └──────┬───────┘     │   Lambda     │
                                └────────────▶│  (imgproc)   │
                                  S3 Event    └──────────────┘

                         ┌──────────────┐
                         │  CloudWatch  │  ◀── Invocations, Errors, P95 Latency
                         │  Dashboard   │
                         └──────────────┘
```

## Components

| Component | Description |
|-----------|-------------|
| **Webhook Lambda** | Receives GitHub webhooks via API Gateway, validates HMAC-SHA256 signatures, normalizes events (push, PR, issues), stores in DynamoDB |
| **Image Processor Lambda** | Triggered by S3 uploads, extracts image metadata (dimensions, format, SHA256 hash), stores results in DynamoDB |
| **DynamoDB** | Single-table design with composite keys and GSI for flexible access patterns. TTL auto-expires old events |
| **CloudFormation** | Nested stacks with parameterized staging/production environments |
| **CloudWatch** | Dashboard tracking invocation counts, error rates, P95 latency, and DynamoDB capacity |

## Project Structure

```
├── cmd/
│   ├── webhook/main.go           # Webhook Lambda entry point
│   └── imgproc/main.go           # Image processor Lambda entry point
├── internal/
│   ├── events/types.go           # Shared event types
│   ├── config/config.go          # Environment config loader
│   ├── store/                    # DynamoDB persistence layer
│   ├── webhook/                  # Webhook handler + signature verification
│   └── imgproc/                  # Image metadata extraction
├── infra/
│   ├── templates/                # CloudFormation nested stacks
│   └── params/                   # Stage-specific parameter files
└── Makefile                      # Build, test, deploy orchestration
```

## DynamoDB Schema

Single-table design with `PK`/`SK` composite key and one GSI:

| Access Pattern | PK | SK |
|---|---|---|
| Webhook by delivery ID | `WEBHOOK#{id}` | `EVENT#{timestamp}` |
| Image metadata by S3 key | `IMAGE#{bucket}/{key}` | `META#{timestamp}` |
| Webhooks by repo (GSI1) | `REPO#{owner/repo}` | `{timestamp}` |
| All images (GSI1) | `IMAGE_META` | `{timestamp}` |

## Prerequisites

- Go 1.21+
- AWS CLI configured with appropriate credentials
- An S3 bucket for Lambda deployment packages

## Build & Test

```bash
# Run all tests with race detector
make test

# Lint
make lint

# Build Lambda binaries (cross-compiled for Linux ARM64)
make build

# Full pipeline: lint → test → build
make all
```

## Deploy

```bash
# Set your deployment bucket
export BUCKET=your-deploy-bucket

# Deploy to staging
make deploy-staging

# Deploy to production
make deploy-prod
```

## Key Design Decisions

- **Go on ARM64 (Graviton)**: 20% cheaper Lambda pricing, better cold start performance
- **`provided.al2023` runtime**: Current-gen custom runtime with `-tags lambda.norpc` for smaller binaries
- **Interface-based testing**: `EventStore` interface enables unit testing without AWS dependencies
- **Structured logging**: `log/slog` JSON output for CloudWatch Logs Insights queries
- **Predictable resource naming**: Breaks CloudFormation circular dependencies between nested stacks
- **Single-table DynamoDB**: Demonstrates access pattern modeling with composite keys and GSI

## Testing

The project has comprehensive unit tests with table-driven test cases:

```bash
$ make test
# webhook: signature verification, handler routing, error cases (89.2% coverage)
# imgproc: PNG/JPEG extraction, hash consistency, error handling (97.6% coverage)
```
