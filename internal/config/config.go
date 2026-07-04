package config

import (
	"context"
	"fmt"
	"os"

	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	secretmanagerpb "cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
)

// Config holds the application runtime configuration.
type Config struct {
	ProjectID         string
	Location          string
	Port              string
	Environment       string
	GeminiFlashModel  string
	GeminiProModel    string
	APISecretToken    string
}

// LoadConfig initializes application configuration from environment variables and Secret Manager.
func LoadConfig(ctx context.Context) (*Config, error) {
	projectID := getEnvOrDefault("GCP_PROJECT_ID", "pacanelegpt-prod-01")
	location := getEnvOrDefault("GCP_LOCATION", "europe-west3")
	port := getEnvOrDefault("PORT", "8080")
	env := getEnvOrDefault("ENVIRONMENT", "prod")

	cfg := &Config{
		ProjectID:        projectID,
		Location:         location,
		Port:             port,
		Environment:      env,
		GeminiFlashModel: "gemini-3.1-flash",
		GeminiProModel:   "gemini-3.1-pro",
	}

	// Fetch sensitive runtime API secret token from GCP Secret Manager if configured
	secretName := os.Getenv("API_SECRET_NAME")
	if secretName != "" {
		token, err := accessSecretVersion(ctx, secretName)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch secret %s: %w", secretName, err)
		}
		cfg.APISecretToken = token
	}

	return cfg, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultValue
}

func accessSecretVersion(ctx context.Context, secretVersionResourceID string) (string, error) {
	client, err := secretmanager.NewClient(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to create secretmanager client: %w", err)
	}
	defer client.Close()

	req := &secretmanagerpb.AccessSecretVersionRequest{
		Name: secretVersionResourceID,
	}

	result, err := client.AccessSecretVersion(ctx, req)
	if err != nil {
		return "", fmt.Errorf("failed to access secret version: %w", err)
	}

	return string(result.Payload.Data), nil
}
