// This is the text that must appear at the top of source files.

package server

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/callstack"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
)

// NewFromBluePrint loads config and prepares a Server from a BluePrint.
func NewFromBluePrint(
	bluePrint *contracts.BluePrint,
) (*Server, error) {
	decorated := callstack.DecorateFuncErr("server.NewFromBluePrint", func() (*Server, error) {
		if bluePrint == nil {
			logging.Error("failed to initialize REST server: blueprint is nil")

			return nil, ErrNilBluePrint
		}

		logging.Info("initializing REST server from blueprint")

		cfg, err := LoadConfig()
		if err != nil {
			return nil, err
		}

		return newServerFromConfig(cfg, bluePrint)
	})

	return decorated()
}

// NewFromRegistrations loads config and prepares a Server.
func NewFromRegistrations(
	registrations []*contracts.RRestAPIRegistration,
) (*Server, error) {
	decorated := callstack.DecorateFuncErr("server.NewFromRegistrations", func() (*Server, error) {
		logging.Info("initializing REST server from registrations", "registration_count", len(registrations))

		bp := contracts.NewBluePrint().WithAPIs(registrations...)

		return NewFromBluePrint(bp)
	})

	return decorated()
}

// StartREST initializes and runs the HTTP server.
// It loads OHM9996_ configuration, mounts reserved health
// endpoints, validates routes, and shuts down on signals.
func StartREST(bluePrint *contracts.BluePrint) error {
	return startREST(context.Background(), bluePrint)
}

// startREST initializes and runs the HTTP server with a caller-provided context.
func startREST(ctx context.Context, bluePrint *contracts.BluePrint) error {
	srv, err := NewFromBluePrint(bluePrint)
	if err != nil {
		return err
	}

	return srv.Start(ctx)
}

// registerBlueprint installs CORS middleware and registers the blueprint routes.
func registerBlueprint(
	srv *Server,
	cfg *Config,
	bp *contracts.BluePrint,
) error {
	corsCfg := loadCORSConfig(cfg)
	srv.SetupMiddlewares(corsCfg)

	return srv.RegisterRoutesWithConfig(bp.Apis(), cfg)
}

// newServerFromConfig constructs a server and installs the blueprint routes.
func newServerFromConfig(
	cfg *Config,
	bp *contracts.BluePrint,
) (*Server, error) {
	srv, err := New(cfg)
	if err != nil {
		logging.Error("failed to create REST server", "error", err)

		return nil, err
	}

	if registerErr := registerBlueprint(srv, cfg, bp); registerErr != nil {
		logging.Error("failed to register REST routes", "error", registerErr)

		return nil, registerErr
	}

	return srv, nil
}
