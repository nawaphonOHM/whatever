package server

import (
	"context"
	"errors"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/callstack"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
)

// NewFromBluePrint loads config and prepares a Server from a BluePrint.
func NewFromBluePrint(
	bluePrint *contracts.BluePrint,
) (*Server, error) {
	return newFromBluePrintContext(context.Background(), bluePrint)
}

// NewFromBluePrintContext loads config and prepares a Server using the caller context.
func NewFromBluePrintContext(ctx context.Context, bluePrint *contracts.BluePrint) (*Server, error) {
	srv, err := newFromBluePrintContext(ctx, bluePrint)
	if err != nil {
		return nil, errors.Join(err)
	}

	return srv, nil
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
	srv, err := newFromBluePrintContext(ctx, bluePrint)
	if err != nil {
		return err
	}

	return srv.Start(ctx)
}

// newFromBluePrintContext initializes a REST server using the caller context.
func newFromBluePrintContext(ctx context.Context, bluePrint *contracts.BluePrint) (*Server, error) {
	decorated := callstack.DecorateContextFunc("server.NewFromBluePrint", func(ctx context.Context) (*Server, error) {
		if bluePrint == nil {
			logging.ErrorContext(ctx, "failed to initialize REST server: blueprint is nil")

			return nil, ErrNilBluePrint
		}

		logging.InfoContext(ctx, "initializing REST server from blueprint")

		cfg, err := loadConfigContext(ctx)
		if err != nil {
			return nil, err
		}

		return newServerFromConfig(ctx, cfg, bluePrint)
	})

	return decorated(ctx)
}

// registerBlueprint installs CORS middleware and registers the blueprint routes.
func registerBlueprint(
	ctx context.Context,
	srv *Server,
	cfg *Config,
	bp *contracts.BluePrint,
) error {
	corsCfg := loadCORSConfigContext(ctx, cfg)
	srv.SetupMiddlewares(corsCfg)

	return mountRoutes(ctx, srv.Engine, bp.Apis(), cfg)
}

// newServerFromConfig constructs a server and installs the blueprint routes.
func newServerFromConfig(
	ctx context.Context,
	cfg *Config,
	bp *contracts.BluePrint,
) (*Server, error) {
	srv, err := newWithContext(ctx, cfg)
	if err != nil {
		logging.ErrorContext(ctx, "failed to create REST server", "error", err)

		return nil, err
	}

	registerErr := registerBlueprint(ctx, srv, cfg, bp)
	if registerErr != nil {
		logging.ErrorContext(ctx, "failed to register REST routes", "error", registerErr)

		return nil, registerErr
	}

	return srv, nil
}
