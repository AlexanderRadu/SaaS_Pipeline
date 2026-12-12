package usecase

import (
	"SaaS_Pipeline/internal/deploy/entity"
	"context"
)

type EventPublisher interface {
	Publish(ctx context.Context, queue string, body []byte) error
}

type DeployService interface {
	Provision(ctx context.Context, input entity.ProvisionInput) (string, error)
	Deprovision(ctx context.Context, input entity.DeprovisionInput) (string, error)
	Update(ctx context.Context, input entity.UpdateInput) (string, error)
}
