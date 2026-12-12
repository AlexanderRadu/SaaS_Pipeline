package v2

import (
	api "SaaS_Pipeline/internal/deploy/api"
	"SaaS_Pipeline/internal/deploy/usecase"
	"context"
	"log/slog"
)

type DeployHandler struct {
	deployService *usecase.DeployUseCase
	log           *slog.Logger
}

func (d *DeployHandler) ProvisionInstance(ctx context.Context, request api.ProvisionInstanceRequestObject) (api.ProvisionInstanceResponseObject, error) {
	//TODO implement me
	panic("implement me")
}

func (d *DeployHandler) DeprovisionInstance(ctx context.Context, request api.DeprovisionInstanceRequestObject) (api.DeprovisionInstanceResponseObject, error) {
	//TODO implement me
	panic("implement me")
}

func (d *DeployHandler) UpdateInstance(ctx context.Context, request api.UpdateInstanceRequestObject) (api.UpdateInstanceResponseObject, error) {
	//TODO implement me
	panic("implement me")
}
