package inbound

import (
	"context"

	"go-prototype/internal/core/domain"
)

type HealthUseCase interface {
	CurrentStatus(ctx context.Context) domain.Health
}
