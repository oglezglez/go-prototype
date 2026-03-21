package service

import (
	"context"

	"go-prototype/internal/core/domain"
)

type HealthService struct {
	appName string
}

func NewHealthService(appName string) HealthService {
	return HealthService{appName: appName}
}

func (service HealthService) CurrentStatus(_ context.Context) domain.Health {
	return domain.Health{
		App:    service.appName,
		Status: "ok",
	}
}
