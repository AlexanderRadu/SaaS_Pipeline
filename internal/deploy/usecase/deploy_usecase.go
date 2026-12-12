package usecase

import (
	"SaaS_Pipeline/internal/deploy/entity"
	"context"
	"log/slog"
)

type DeployUseCase struct {
	deploy DeployService
	log    *slog.Logger
}

func NewDeployUseCase(d DeployService, log *slog.Logger) *DeployUseCase {
	return &DeployUseCase{
		deploy: d,
		log:    log,
	}
}

func (d *DeployUseCase) Provision(ctx context.Context, input entity.ProvisionInput) error {
	return nil
}

func (d *DeployUseCase) Deprovision(ctx context.Context, input entity.DeprovisionInput) error {
	return nil
}

func (d *DeployUseCase) Update(ctx context.Context, input entity.UpdateInput) error {
	return nil
}
