package service

import (
	"SaaS_Pipeline/internal/deploy/entity"
	"SaaS_Pipeline/internal/deploy/gen/events"
	"SaaS_Pipeline/internal/deploy/usecase"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
)

type DeployService struct {
	rmq         usecase.EventPublisher
	logger      *slog.Logger
	taskQueue   string
	statusQueue string
}

func NewDeployService(rmq usecase.EventPublisher, log *slog.Logger, taskQueue, statusQueue string) *DeployService {
	return &DeployService{
		rmq:         rmq,
		logger:      log,
		taskQueue:   taskQueue,
		statusQueue: statusQueue,
	}
}

func (s *DeployService) Provision(ctx context.Context, input entity.ProvisionInput) (string, error) {
	operationID := uuid.New().String()

	task := events.DeployTaskEvent{
		InstanceId:  input.InstanceID,
		OperationId: operationID,
		ServiceId:   &input.ServiceID,
		TaskType:    events.DeployTaskEventTaskTypeProvision,
		UserId:      int(input.UserID),
		Parameters:  input.Parameters,
	}

	if err := s.publishJSON(ctx, s.taskQueue, task); err != nil {
		return "", fmt.Errorf("publish provision task: %w", err)
	}

	s.logger.InfoContext(ctx, "provision task queued",
		slog.String("operation_id", operationID),
		slog.String("instance_id", input.InstanceID),
		slog.Int64("user_id", input.UserID),
	)

	s.publishStatus(ctx, events.InstanceStatusEvent{
		OperationId: operationID,
		InstanceId:  input.InstanceID,
		UserId:      int(input.UserID),
		ServiceName: &input.ServiceID,
		Status:      events.InstanceStatusEventStatusProvisioning,
	})
	return operationID, nil
}

func (s *DeployService) Deprovision(ctx context.Context, input entity.DeprovisionInput) (string, error) {
	operationID := uuid.New().String()

	task := events.DeployTaskEvent{
		OperationId: operationID,
		UserId:      int(input.UserID),
		TaskType:    events.DeployTaskEventTaskTypeDeprovision,
		InstanceId:  input.InstanceID,
	}

	if err := s.publishJSON(ctx, s.taskQueue, task); err != nil {
		return "", fmt.Errorf("publish deprovision task: %w", err)
	}

	s.logger.InfoContext(ctx, "deprovision task queued",
		slog.String("operation_id", operationID),
		slog.String("instance_id", input.InstanceID),
		slog.Int64("user_id", input.UserID),
	)

	s.publishStatus(ctx, events.InstanceStatusEvent{
		OperationId: operationID,
		InstanceId:  input.InstanceID,
		UserId:      int(input.UserID),
		Status:      events.InstanceStatusEventStatusDeleting,
	})

	return operationID, nil
}

func (s *DeployService) Update(ctx context.Context, input entity.UpdateInput) (string, error) {
	operationID := uuid.New().String()

	task := events.DeployTaskEvent{
		InstanceId:  input.InstanceID,
		OperationId: operationID,
		ServiceId:   &input.ServiceID,
		TaskType:    events.DeployTaskEventTaskTypeUpdate,
		UserId:      int(input.UserID),
		Parameters:  input.Parameters,
	}

	if err := s.publishJSON(ctx, s.taskQueue, task); err != nil {
		return "", fmt.Errorf("update task: %w", err)
	}

	s.logger.InfoContext(ctx, "update task queued",
		slog.String("operation_id", operationID),
		slog.String("instance_id", input.InstanceID),
		slog.Int64("user_id", input.UserID),
	)

	s.publishStatus(ctx, events.InstanceStatusEvent{
		OperationId: operationID,
		InstanceId:  input.InstanceID,
		UserId:      int(input.UserID),
		ServiceName: &input.ServiceID,
		Status:      events.InstanceStatusEventStatusUpdating,
	})
	return operationID, nil
}

func (s *DeployService) publishStatus(ctx context.Context, event events.InstanceStatusEvent) {
	if err := s.publishJSON(ctx, s.statusQueue, event); err != nil {
		s.logger.ErrorContext(ctx, "failed to publish status update",
			slog.String("instance_id", event.InstanceId),
			slog.String("operation_id", event.OperationId),
			slog.Int("user_id", event.UserId),
			slog.String("status", string(event.Status)),
			slog.Any("error", event.Error),
		)
	}
}

func (s *DeployService) publishJSON(ctx context.Context, queue string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshall payload: %w", err)
	}
	if err = s.rmq.Publish(ctx, queue, body); err != nil {
		return fmt.Errorf("publish payload: %w", err)
	}
	return nil
}
