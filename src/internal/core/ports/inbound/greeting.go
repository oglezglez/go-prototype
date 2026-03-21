package inbound

import (
	"context"

	"go-prototype/internal/core/domain"
)

type GreetingUseCase interface {
	BuildGreeting(ctx context.Context, name string) domain.Greeting
}
