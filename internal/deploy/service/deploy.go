package service

import (
	"SaaS_Pipeline/internal/deploy/gen/events"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
)

type EventPublisher interface {
	Publish(ctx context.Context, queue string, body []byte) error
}

type DeployService struct {
	rmq         EventPublisher
	logger      *slog.Logger
	taskQueue   string
	statusQueue string
}

func NewDeployService(rmq EventPublisher, log *slog.Logger, taskQueue, statusQueue string) *DeployService {
	return &DeployService{
		rmq:         rmq,
		logger:      log,
		taskQueue:   taskQueue,
		statusQueue: statusQueue,
	}
}

func (s *DeployService) Provision(ctx context.Context, userID int64, instanceID, serviceID string) (string, error) {
	operationID := uuid.New().String()

	task := events.DeployTaskEvent{
		InstanceId:  instanceID,
		OperationId: operationID,
		ServiceId:   &serviceID,
		TaskType:    events.DeployTaskEventTaskTypeProvision,
		UserId:      int(userID),
	}

	if err := s.publishJSON(ctx, s.taskQueue, task); err != nil {
		return "", fmt.Errorf("publish provision task: %w", err)
	}

	s.logger.InfoContext(ctx, "provision task queued",
		slog.String("operation_id", operationID),
		slog.String("instance_id", instanceID),
		slog.Int64("user_id", userID),
	)

	s.publishStatus(ctx, events.InstanceStatusEvent{
		OperationId: operationID,
		InstanceId:  instanceID,
		UserId:      int(userID),
		ServiceName: &serviceID,
		Status:      events.InstanceStatusEventStatusProvisioning,
	})
	return operationID, nil
}

func (s *DeployService) Deprovision(ctx context.Context, userID int64, instanceID string) (string, error) {
	operationID := uuid.New().String()

	task := events.DeployTaskEvent{
		OperationId: operationID,
		UserId:      int(userID),
		TaskType:    events.DeployTaskEventTaskTypeDeprovision,
		InstanceId:  instanceID,
	}

	if err := s.publishJSON(ctx, s.taskQueue, task); err != nil {
		return "", fmt.Errorf("publish deprovision task: %w", err)
	}

	s.logger.InfoContext(ctx, "deprovision task queued",
		slog.String("operation_id", operationID),
		slog.String("instance_id", instanceID),
		slog.Int64("user_id", userID),
	)

	s.publishStatus(ctx, events.InstanceStatusEvent{
		OperationId: operationID,
		InstanceId:  instanceID,
		UserId:      int(userID),
		Status:      events.InstanceStatusEventStatusDeleting,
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
	if err := s.rmq.Publish(ctx, queue, body); err != nil {
		return fmt.Errorf("publish payload: %w", err)
	}
	return nil
}
