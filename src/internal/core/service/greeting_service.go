package service

import (
	"context"
	"fmt"
	"strings"

	"go-prototype/internal/core/domain"
)

type GreetingService struct {
	appName     string
	message     string
	defaultName string
}

func NewGreetingService(appName string, message string, defaultName string) GreetingService {
	return GreetingService{
		appName:     appName,
		message:     message,
		defaultName: defaultName,
	}
}

func (service GreetingService) BuildGreeting(_ context.Context, name string) domain.Greeting {
	resolvedName := strings.TrimSpace(name)
	if resolvedName == "" {
		resolvedName = service.defaultName
	}

	return domain.Greeting{
		App:     service.appName,
		Name:    resolvedName,
		Message: fmt.Sprintf("%s, %s!", service.message, resolvedName),
	}
}
