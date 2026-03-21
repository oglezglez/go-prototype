package composite

import (
	"context"
	"errors"
	"fmt"
	"sync"

	inbound "go-prototype/internal/core/ports/inbound"
)

type Server struct {
	servers []inbound.Server
}

func NewServer(servers ...inbound.Server) *Server {
	return &Server{servers: servers}
}

func (server *Server) Run(ctx context.Context) error {
	if len(server.servers) == 0 {
		return errors.New("no inbound servers configured")
	}

	runContext, cancel := context.WithCancel(ctx)
	defer cancel()

	errChan := make(chan error, len(server.servers))
	var waitGroup sync.WaitGroup

	for _, nestedServer := range server.servers {
		waitGroup.Add(1)
		go func(nestedServer inbound.Server) {
			defer waitGroup.Done()
			if err := nestedServer.Run(runContext); err != nil {
				errChan <- err
				cancel()
			}
		}(nestedServer)
	}

	waitGroup.Wait()
	close(errChan)

	for err := range errChan {
		if err != nil {
			return fmt.Errorf("inbound server failed: %w", err)
		}
	}

	return nil
}
