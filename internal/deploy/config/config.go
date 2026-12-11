package config

import (
	"SaaS_Pipeline/pkg/config"
	"fmt"
)

type Config struct {
	Env               string
	Port              string
	RabbitMQURL       string
	CatalogServiceURL string
	InternalAPIToken  string
	DeployTaskQueue   string
	StatusQueueName   string
	ServiceName       string
}

func New(EnvFilePath string) (*Config, error) {
	if err := config.LoadDotEnv(".env"); err != nil {
		return nil, fmt.Errorf("config.New: %w", err)
	}
	env := config.Get("DEPLOY_APP_ENV", "local")
	port := config.Get("DEPLOY_APP_PORT", "3030")
	amqpURL := config.MustGet("RABBITMQ_URL")
	catalogURL := config.Get("CATALOG_SERVICE_URL", "http://catalog-service:8080")
	internalAPIToken := config.MustGet("INTERNAL_API_TOKEN")
	deployTaskQueue := config.MustGet("DEPLOY_TASK_QUEUE_NAME")
	statusQueueName := config.MustGet("STATUS_QUEUE_NAME")
	serviceName := config.MustGet("DEPLOY_SERVICE_NAME")

	return &Config{
		Env:               env,
		Port:              port,
		RabbitMQURL:       amqpURL,
		CatalogServiceURL: catalogURL,
		InternalAPIToken:  internalAPIToken,
		DeployTaskQueue:   deployTaskQueue,
		StatusQueueName:   statusQueueName,
		ServiceName:       serviceName,
	}, nil
}
