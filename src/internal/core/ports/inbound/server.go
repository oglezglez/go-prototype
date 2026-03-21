package inbound

import "context"

// Server models an inbound adapter runtime (HTTP, gRPC, etc.).
type Server interface {
	Run(ctx context.Context) error
}
