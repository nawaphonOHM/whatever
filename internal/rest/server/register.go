// This is the text that must appear at the top of source files.

package server

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/logging/callstack"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/health"
	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
)

const (
	// reservedHealthRouteCount counts the health and readiness endpoints.
	reservedHealthRouteCount = 2
)

// RegisterRoutesWithConfig validates registrations against cfg and mounts routes and health endpoints.
func RegisterRoutesWithConfig(
	engine *gin.Engine,
	registrations []*contracts.RRestAPIRegistration,
	cfg *Config,
) error {
	return mountRoutes(context.Background(), engine, registrations, cfg)
}

// RegisterRoutesWithVersion validates and mounts API registrations with standard API group.
func RegisterRoutesWithVersion(engine *gin.Engine, regs []*contracts.RRestAPIRegistration, version string) error {
	cfg := DefaultConfig()

	cfg.AppVersion = version

	return RegisterRoutesWithConfig(engine, regs, cfg)
}

// mountRoutes validates and mounts routes with context-aware logs.
func mountRoutes(ctx context.Context, engine *gin.Engine, regs []*contracts.RRestAPIRegistration, cfg *Config) error {
	decorated := callstack.DecorateContext("server.RegisterRoutesWithConfig", func(ctx context.Context) error {
		serverConfig := resolveConfigContext(ctx, cfg)

		res, err := validateRegistrationsWithResult(regs)
		if err != nil {
			return err
		}

		logging.InfoContext(ctx, "registering REST routes",
			"route_count", len(res.routes),
			"version", serverConfig.AppVersion,
			"api_group", string(res.group),
		)
		mountHealthEndpoints(engine, serverConfig.AppVersion)
		logging.InfoContext(ctx, "registered reserved health endpoints",
			"paths", []string{ReservedHealthPath, ReservedReadyPath},
		)
		mountvalidatedRoutes(engine, res.routes)
		logging.InfoContext(
			ctx,
			"route registration complete",
			"total_routes",
			len(res.routes)+reservedHealthRouteCount,
		)

		return nil
	})

	return decorated(ctx)
}

// mountvalidatedRoutes registers validated routes onto the engine.
func mountvalidatedRoutes(
	engine *gin.Engine,
	routes []*validatedRoute,
) {
	for _, route := range routes {
		handlers := buildRouteHandlers(route)
		engine.Handle(route.Method, route.Path, handlers...)
	}
}

// mountHealthEndpoints registers reserved health probes.
func mountHealthEndpoints(engine *gin.Engine, version string) {
	hh := health.New(version)
	engine.GET(ReservedHealthPath, hh.Health)
	engine.GET(ReservedReadyPath, hh.Ready)
}
