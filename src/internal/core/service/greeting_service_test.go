package service

import (
	"context"
	"testing"
)

func TestGreetingServiceBuildGreetingUsesDefaultName(t *testing.T) {
	service := NewGreetingService("go-prototype", "Hello", "World")

	greeting := service.BuildGreeting(context.Background(), "   ")

	if greeting.Name != "World" {
		t.Fatalf("expected default name World, got %q", greeting.Name)
	}

	if greeting.Message != "Hello, World!" {
		t.Fatalf("expected message Hello, World!, got %q", greeting.Message)
	}
}

func TestGreetingServiceBuildGreetingUsesProvidedName(t *testing.T) {
	service := NewGreetingService("go-prototype", "Hola", "World")

	greeting := service.BuildGreeting(context.Background(), "Oscar")

	if greeting.Name != "Oscar" {
		t.Fatalf("expected name Oscar, got %q", greeting.Name)
	}

	if greeting.Message != "Hola, Oscar!" {
		t.Fatalf("expected message Hola, Oscar!, got %q", greeting.Message)
	}
}
