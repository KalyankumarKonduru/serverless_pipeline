package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/kalyankumarkonduru/serverless-pipeline/internal/config"
	"github.com/kalyankumarkonduru/serverless-pipeline/internal/store"
	"github.com/kalyankumarkonduru/serverless-pipeline/internal/webhook"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg := config.Load()
	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background())
	if err != nil {
		slog.Error("failed to load AWS config", "error", err)
		os.Exit(1)
	}

	dynamoClient := dynamodb.NewFromConfig(awsCfg)
	eventStore := store.NewDynamoStore(dynamoClient, cfg.TableName)
	handler := webhook.NewHandler(eventStore, []byte(cfg.GitHubWebhookSecret))

	slog.Info("starting webhook handler", "stage", cfg.Stage, "table", cfg.TableName)
	lambda.Start(handler.HandleRequest)
}
