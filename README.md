# whatever

[![CI](https://github.com/nawaphonOHM/whatever/actions/workflows/ci.yml/badge.svg)](https://github.com/nawaphonOHM/whatever/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/go-%3E%3D1.27.5-00ADD8?style=flat&logo=go)](https://go.dev/)
[![Go Reference](https://pkg.go.dev/badge/github.com/nawaphonOHM/whatever/v3.svg)](https://pkg.go.dev/github.com/nawaphonOHM/whatever/v3)
[![Go Report Card](https://goreportcard.com/badge/github.com/nawaphonOHM/whatever/v3)](https://goreportcard.com/report/github.com/nawaphonOHM/whatever/v3)

A production-ready, modular Go library designed to bootstrap high-performance microservices and RESTful API applications. It provides declarative Blueprint routing with preflight collision validation, encapsulated Gin HTTP server lifecycle management with signal-driven graceful shutdown, standardized RFC 9457 Problem Details error responses, uniform success envelopes, structured logging with `log/slog`, native OpenTelemetry distributed tracing correlation, managed MongoDB connectivity, a provider-neutral typed SQL ORM, cloud object storage for AWS S3, Google Cloud Storage, and S3-compatible endpoints, Testcontainers utilities for MongoDB and Firestore, an Azurite Azure Storage emulator wrapper, and ergonomic MongoDB test harnesses with automated fixture cleanup.

---

## Table of Contents

- [Prerequisites & Installation](#prerequisites--installation)
- [Architecture & Directory Layout](#architecture--directory-layout)
- [Package Catalog & Feature Matrix](#package-catalog--feature-matrix)
  - [`pkg/rest`](#pkgrest)
  - [`pkg/logging`](#pkglogging)
  - [`pkg/logger`](#pkglogger)
  - [`pkg/mongodb`](#pkgmongodb)
  - [`pkg/orm`](#pkgorm)
  - [`pkg/sqlbuilder`](#pkgsqlbuilder)
  - [`pkg/uuids`](#pkguuids)
  - [`pkg/storage`](#pkgstorage)
  - [`pkg/testcontainers/firestore`](#pkgtestcontainersfirestore)
  - [`pkg/testcontainers/azurite`](#pkgtestcontainersazurite)
  - [`pkg/testcontainers/mongodb`](#pkgtestcontainersmongodb)
  - [`pkg/testing/mongodb`](#pkgtestingmongodb)
- [Quick Start](#quick-start)
- [REST Routing & Blueprint API](#rest-routing--blueprint-api)
  - [Blueprint & Server Middleware Pipeline](#blueprint--server-middleware-pipeline)
  - [Declarative Registration Model](#declarative-registration-model)
  - [HTTP Methods](#http-methods)
  - [API Registration Groups & Path Resolution](#api-registration-groups--path-resolution)
  - [CORS & Blueprint Metadata](#cors--blueprint-metadata)
  - [Middleware Pipeline](#middleware-pipeline)
  - [Preflight Route Validation & Safeguards](#preflight-route-validation--safeguards)
  - [Route Deprecation (RFC 9745)](#route-deprecation-rfc-9745)
- [Request Context (`rest.Context`)](#request-context-restcontext)
  - [URL Parameters & Request Metadata](#url-parameters--request-metadata)
  - [Query Parameters](#query-parameters)
  - [Form Parameters](#form-parameters)
  - [Headers & Cookies](#headers--cookies)
  - [Request Binding](#request-binding)
  - [Typed Context Values](#typed-context-values)
  - [Complete Handler Example](#complete-handler-example)
- [Standardized Response Envelopes](#standardized-response-envelopes)
  - [Response Interface](#response-interface)
  - [Success Responses](#success-responses)
  - [RFC 9457 Problem Details](#rfc-9457-problem-details)
- [Structured Logging (`pkg/logging` & `pkg/logger`)](#structured-logging-pkglogging--pkglogger)
  - [Package-Level Logging API (`pkg/logging`)](#package-level-logging-api-pkglogging)
  - [Log Severity Levels](#log-severity-levels)
  - [Output Formats & Serialization](#output-formats--serialization)
  - [Google Cloud Logging JSON Format](#google-cloud-logging-json-format)
  - [OpenTelemetry Trace Correlation](#opentelemetry-trace-correlation)
  - [HTTP Access Logging Middleware (`pkg/logger`)](#http-access-logging-middleware-pkglogger)
- [Distributed Tracing & Observability](#distributed-tracing--observability)
  - [OpenTelemetry Architecture](#opentelemetry-architecture)
  - [Tracer Provider Initialization](#tracer-provider-initialization)
  - [Exporter Protocols & Transports](#exporter-protocols--transports)
  - [Sampling Strategies](#sampling-strategies)
  - [Resource Detection & Attributes](#resource-detection--attributes)
  - [W3C Distributed Context Propagation](#w3c-distributed-context-propagation)
  - [HTTP Tracing Middleware](#http-tracing-middleware)
- [Reserved Framework Endpoints](#reserved-framework-endpoints)
  - [Liveness Probe (`GET /health`)](#liveness-probe-get-health)
  - [Readiness Probe (`GET /ready`)](#readiness-probe-get-ready)
  - [Runtime Profiling & Metrics](#runtime-profiling--metrics)
  - [Collision Protection Guarantees](#collision-protection-guarantees)
- [MongoDB Client (`pkg/mongodb`)](#mongodb-client-pkgmongodb)
  - [Connecting & Lifecycle](#connecting--lifecycle)
  - [Two-Phase Automatic TLS Fallback](#two-phase-automatic-tls-fallback)
  - [Startup Connectivity Verification](#startup-connectivity-verification)
  - [Database & Collection Handles](#database--collection-handles)
  - [Readiness & Health Verification](#readiness--health-verification)
  - [Raw Driver Access](#raw-driver-access)
  - [BSON Helpers & Serialization](#bson-helpers--serialization)
  - [Termination Hooks & Sentinel Errors](#termination-hooks--sentinel-errors)
- [Cloud Object Storage (`pkg/storage`)](#cloud-object-storage-pkgstorage)
  - [Connecting & Lifecycle](#connecting--lifecycle-1)
  - [Automatic Cloud Provider Detection](#automatic-cloud-provider-detection-internal-architecture)
  - [URL Sanitization & Security Redaction](#url-sanitization--security-redaction-internal-helpers)
  - [Modular Connection Pipeline & Compatibility Diagnostics](#modular-connection-pipeline--compatibility-diagnostics)
  - [Object Operations & Stream Management](#object-operations--stream-management)
  - [Pre-signed URLs](#pre-signed-urls)
  - [Connectivity Probing & Readiness](#connectivity-probing--readiness)
  - [Termination Hooks & Sentinel Errors](#termination-hooks--sentinel-errors-1)
- [Typed SQL ORM (`pkg/orm`)](#typed-sql-orm-pkgorm)
  - [Model Mapping](#model-mapping)
  - [Table Builder & DDL Metadata](#table-builder--ddl-metadata)
  - [Repository CRUD & Named Callbacks](#repository-crud--named-callbacks)
  - [Safe Expressions](#safe-expressions)
  - [DDL Modes](#ddl-modes)
  - [Transactions & Read Batches](#transactions--read-batches)
  - [Provider Contracts](#provider-contracts)
  - [Sentinel Errors](#sentinel-errors)
- [Firestore Testcontainers (`pkg/testcontainers/firestore`)](#firestore-testcontainers-pkgtestcontainersfirestore)
  - [Container Lifecycle & Startup](#container-lifecycle--startup)
  - [Functional Options & Customization](#functional-options--customization)
  - [Connection Getters & Container Methods](#connection-getters--container-methods)
  - [Constants & Sentinel Errors](#constants--sentinel-errors)
- [Azurite Testcontainers (`pkg/testcontainers/azurite`)](#azurite-testcontainers-pkgtestcontainersazurite)
  - [S3 Gateway Integration](#s3-gateway-integration)
- [MongoDB Testcontainers (`pkg/testcontainers/mongodb`)](#mongodb-testcontainers-pkgtestcontainersmongodb)
  - [Container Lifecycle & Startup](#container-lifecycle--startup-1)
  - [Functional Options & Customization](#functional-options--customization-1)
  - [Connection Getters & Managed Client](#connection-getters--managed-client)
  - [Integration Testing Patterns](#integration-testing-patterns)
  - [Constants & Sentinel Errors](#constants--sentinel-errors-1)
- [MongoDB Testing Toolkit (`pkg/testing/mongodb`)](#mongodb-testing-toolkit-pkgtestingmongodb)
  - [Architectural Separation & Test State Isolation](#architectural-separation--test-state-isolation)
  - [URI Connection & Functional Options](#uri-connection--functional-options)
  - [Automated testing.TB Lifecycle Integration](#automated-testingtb-lifecycle-integration)
  - [Database & Collection Fixtures](#database--collection-fixtures)
  - [Parallel Subtest Isolation](#parallel-subtest-isolation)
  - [Constants & Sentinel Errors](#constants--sentinel-errors-1)
- [Configuration](#configuration)
  - [Server General Settings](#server-general-settings)
  - [Server Timeouts](#server-timeouts)
  - [Server Resource Limits](#server-resource-limits)
  - [HTTP Path & Routing Handling](#http-path--routing-handling)
  - [Upstream Proxy & Forwarded Headers](#upstream-proxy--forwarded-headers)
  - [CORS Policy Configuration](#cors-policy-configuration)
  - [OpenTelemetry Tracing Configuration](#opentelemetry-tracing-configuration)
  - [MongoDB Configuration](#mongodb-configuration)
  - [ORM Configuration](#orm-configuration)
  - [Object Storage Configuration](#object-storage-configuration)
  - [Structured Logger Configuration](#structured-logger-configuration)
- [Consumer Bootstrap](#consumer-bootstrap)
- [Development Workflows](#development-workflows)
  - [Makefile Targets](#makefile-targets)
  - [Testing & Code Coverage](#testing--code-coverage)
    - [Docker-Dependent Testcontainers Integration Tests](#docker-dependent-testcontainers-integration-tests)
  - [Static Analysis & Linting](#static-analysis--linting)
  - [Code Formatting](#code-formatting)
  - [Dependency Management & Verification](#dependency-management--verification)
  - [Full Verification Pipeline](#full-verification-pipeline)
- [Continuous Integration](#continuous-integration)

---

## Prerequisites & Installation

### Prerequisites

- **Go**: Version `1.27.5` or higher, as declared by this module's `go.mod`.

### Installation

Install the library in your Go module:

```bash
go get github.com/nawaphonOHM/whatever/v3
```

---

## Architecture & Directory Layout

This repository is structured as a modular library. Consuming microservices import public packages under `pkg/` while internal engine wiring, telemetry providers, and route validation logic remain encapsulated under `internal/`.

```
.
├── internal/
│   ├── json_schema/            # Embedded JSON schemas and validation helpers
│   ├── logging/
│   │   ├── callstack/          # Call-stack and contextual logging helpers
│   │   ├── central/            # Centralized logging event types
│   │   ├── config/            # Logging environment configuration loader, level parsing, and validation
│   │   └── core/              # Core logger engine, slog handler pipeline, OTel trace correlation, and test hooks
│   ├── mongodb/
│   │   ├── client/            # Managed MongoDB v2 client wrapper, pooling, and TLS fallback
│   │   └── config/            # MongoDB environment configuration loader and validation
│   ├── orm/
│   │   ├── batch/
│   │   │   └── config/        # Loads the ORM read batch memory limit
│   │   ├── catalog/           # Defines provider-neutral database schema inspection results
│   │   ├── contracts/         # Defines provider-neutral ORM types and interfaces
│   │   ├── crud/              # Provides typed CRUD and named SQL execution
│   │   ├── ddl/               # Validates and applies ORM table schemas using the configured DDL mode
│   │   │   └── config/        # Loads provider-neutral ORM DDL configuration
│   │   ├── expr/              # Provides safe expressions for sqlbuilder queries
│   │   ├── fieldmap/          # Maps Go struct fields to database columns
│   │   ├── schema/            # Generates CREATE TABLE and CREATE INDEX statements
│   │   └── table/             # Builds and validates typed table metadata
│   ├── opentelemetry/
│   │   ├── config/            # OTel exporter and sampler configuration
│   │   ├── middleware/        # OTel HTTP tracing middleware and W3C trace propagation
│   │   └── provider/          # Tracer provider initialization, samplers, and OTLP exporters
│   ├── rest/
│   │   ├── config/            # REST server environment configuration loader and validation
│   │   ├── contracts/         # Core API, Context, Blueprint, and Response interfaces
│   │   ├── health/            # Built-in liveness (/health) and readiness (/ready) probe handlers
│   │   ├── middleware/        # CORS, Panic Recovery, Request ID, and Access Log middlewares
│   │   ├── problem/           # RFC 9457 Problem Details error response implementation
│   │   └── server/            # Gin engine bootstrap, preflight route validation, and server lifecycle
│   ├── storage/
│   │   ├── client/            # Managed S3/GCS storage client wrapper, options, and operations
│   │   ├── config/            # Storage environment configuration loader and validation
│   │   ├── contracts/         # Abstract storage contracts, models, and sentinel errors
│   │   ├── detector/          # URL pattern-based cloud provider detector (AWS, GCS, S3-compatible)
│   │   └── urlutil/            # Storage URL parsing and credential redaction helpers
│   ├── testcontainers/
│   │   ├── azurite/           # Azurite emulator container integration and lifecycle
│   │   ├── firestore/         # Testcontainers Firestore module integration, lifecycle, and emulator wiring
│   │   └── mongodb/           # Testcontainers MongoDB module integration, lifecycle, and client wiring
│   └── testing/
│       └── mongodb/           # Test client engine, options builder, fixture management, and testing.TB hooks
├── pkg/
│   ├── logger/                # Gin HTTP access logging middleware with OTel trace correlation
│   ├── logging/               # Package-level structured logging facade and severity levels
│   ├── mongodb/               # Public MongoDB connection entrypoint and managed client
│   ├── orm/                   # Provider-neutral typed SQL ORM facade
│   ├── rest/                  # Declarative Blueprint routing contracts, Context, Response, and StartREST
│   ├── sqlbuilder/            # Public SQL builder type aliases and flavor constants
│   ├── storage/               # Public Cloud Object Storage entrypoint and managed client
│   ├── testcontainers/
│   │   ├── azurite/           # Public Azurite emulator runner, options, and service URL accessors
│   │   ├── firestore/         # Public Testcontainers Firestore emulator runner, options, and container handle
│   │   └── mongodb/           # Public Testcontainers MongoDB testing runner, options, and container handle
│   ├── testing/
│   │   └── mongodb/           # Public MongoDB test client, functional options, fixture helpers, and testing.TB helpers
│   └── uuids/                 # Public UUID type aliases, constructors, and parsers
├── .github/
│   └── workflows/
│       └── ci.yml             # Continuous integration pipeline
├── ai-cheat-detector.sh       # Rejects disallowed //nolint directives
├── docs/
│   └── storage-compatibility-release-notes.md # Storage compatibility release notes
├── Makefile                   # Local development, test, and build targets
├── go.mod                     # Go module definition (Go 1.27.5+)
├── go.sum                     # Go module checksums
└── README.md                  # Project documentation
```

---

## Package Catalog & Feature Matrix

The toolkit is divided into focused public packages under `pkg/`. Code blocks are illustrative unless identified as complete examples; short fragments may omit imports, application-specific handlers, and surrounding function context.

| Package | Primary Role | Key Types & Functions | Underlying Technology |
|---|---|---|---|
| [`pkg/rest`](#pkgrest) | Declarative REST API framework, context, response envelopes, & server lifecycle | `rest.NewBluePrint()`, `rest.ExportableAPI`, `rest.StartREST()`, `rest.OK()`, `rest.BadRequest()` | `gin-gonic/gin`, RFC 9457 |
| [`pkg/logging`](#pkglogging) | Environment-driven structured logging facade with extended levels, GCP Cloud Logging format, & OTel trace injection | `logging.Info()`, `logging.InfoContext()`, `logging.ErrorContext()`, `logging.FatalContext()`, `logging.LogAttrs()` | `log/slog`, `go.opentelemetry.io/otel` |
| [`pkg/logger`](#pkglogger) | Gin HTTP access logging middleware with trace context correlation & GCP httpRequest formatting | `logger.Logger()`, `logger.WithLogger()`, `logger.WithConfig()`, `logger.GetRequestID()` | `gin-gonic/gin`, `log/slog`, OpenTelemetry |
| [`pkg/mongodb`](#pkgmongodb) | Managed MongoDB client with auto-TLS fallback, pooling & health verification | `mongodb.Connect()`, `client.Database()`, `client.Collection()`, `client.Ping()`, `client.RawClient()` | `go.mongodb.org/mongo-driver/v2` |
| [`pkg/orm`](#pkgorm) | Provider-neutral typed SQL ORM for CRUD, schema metadata, DDL, transactions, and expressions | `orm.NewTable()`, `orm.NewRepository()`, `orm.ApplyDDL()`, `orm.WithTransaction()`, `orm.Expressions()` | `huandu/go-sqlbuilder` (re-exported by `pkg/sqlbuilder`) |
| [`pkg/sqlbuilder`](#pkgsqlbuilder) | Type aliases for the SQL builders, conditions, and flavors used by the ORM | `sqlbuilder.SelectBuilder`, `sqlbuilder.Cond`, `sqlbuilder.PostgreSQL` | `huandu/go-sqlbuilder` |
| [`pkg/uuids`](#pkguuids) | UUID type aliases, constructors, and parsers | `uuids.New()`, `uuids.NewTimeOrdered()`, `uuids.Parse()`, `uuids.MustParse()` | `google/uuid` |
| [`pkg/storage`](#pkgstorage) | Cloud object storage client for AWS S3, Google Cloud Storage, & S3-compatible endpoints | `storage.Connect()`, `client.PutObject()`, `client.GetObject()`, `client.PresignGetObject()`, `client.Ping()` | `aws/aws-sdk-go-v2/service/s3` |
| [`pkg/testcontainers/azurite`](#pkgtestcontainersazurite) | Azurite Azure Storage emulator container for integration tests | `azurite.Run()`, `container.BlobServiceURL()`, `container.QueueServiceURL()`, `container.TableServiceURL()`, `container.Terminate()` | `testcontainers-go`, Docker |
| [`pkg/testcontainers/firestore`](#pkgtestcontainersfirestore) | Ephemeral Firestore emulator containers for integration tests | `firestore.Run()`, `container.URI()`, `container.Host()`, `container.Port()`, `container.Terminate()` | `testcontainers-go`, Docker |
| [`pkg/testcontainers/mongodb`](#pkgtestcontainersmongodb) | Ephemeral MongoDB containers with automated lifecycle and connection wiring for integration tests | `mongodb.Run()`, `container.Client()`, `container.ConnectionString()`, `container.Terminate()` | `testcontainers-go`, Docker |
| [`pkg/testing/mongodb`](#pkgtestingmongodb) | Test MongoDB client with URI/options connectivity, automated `testing.TB` teardown, & fixture cleanup | `mongodb.NewTestClientURI()`, `mongodb.NewTestClient()`, `mongodb.ConnectURI()`, `client.TruncateCollections()` | `go.mongodb.org/mongo-driver/v2` |

### `pkg/rest`

The primary REST framework package provides declarative route registration contracts, typed request context access, standardized JSON response envelopes, and complete server lifecycle management:

- **Declarative Blueprint Routing**: Define route groups using `rest.RRestAPIRegistration` and `rest.ExportableAPI` with semantic versioning (`/api/v1`, `/api/v2`) and automated canonical URL path calculation.
- **Preflight Route Validation**: Detects conflicting paths, duplicate route definitions, missing handlers, and reserved health endpoint collisions at bootstrap before binding sockets.
- **RFC 9457 Problem Details**: Compliant error representations (`rest.BadRequest`, `rest.Unauthorized`, `rest.Forbidden`, `rest.NotFound`, `rest.InternalServerError`, `rest.Error`).
- **Standardized Response Builders**: Consistent JSON success formatting (`rest.OK`, `rest.Created`, `rest.NoContent`, `rest.JSON`).
- **Context Abstraction**: Unified `rest.Context` interface for URL params, query parameters, headers, cookies, JSON payload binding (`c.ShouldBindJSON`), and typed context values.
- **CORS Configuration**: Inline YAML or JSON policies supplied through `OHM9996_SERVER_CORS_YML_YAML` or `OHM9996_SERVER_CORS_JSON`, validated against the existing schema (disabled by default).
- **Built-in Probes & Lifecycle**: Mounts reserved `/health` (liveness) and `/ready` (readiness) probe endpoints and provides signal-driven graceful shutdown via `rest.StartREST(bp)`.

### `pkg/logging`

Structured logging built on Go standard library `log/slog` with extended severity levels, automated environment configuration, Google Cloud Logging JSON formatting, and native OpenTelemetry correlation:

- **Zero-Boilerplate Package API**: Call package-level functions directly (`logging.Info`, `logging.InfoContext`, `logging.Error`, `logging.FatalContext`) without manual instantiation.
- **Environment-Driven Configuration**: Configured seamlessly via `OHM9996_LOGGING_*` and `OHM9996_CLOUD_PROVIDER` environment variables with safe production defaults (`stdout`, `info`, `text`).
- **Extended Severity Levels**: Native support for `TRACE` (level -8) and `FATAL` (level 12) in addition to standard `DEBUG`, `INFO`, `WARN`, `ERROR`.
- **Flexible Formats & Destinations**: Output to `stdout`, `stderr`, `discard`, or file paths in `text` or `json` format.
- **Google Cloud Logging Compatibility**: Automatic transformation into Google Cloud Logging LogEntry JSON format (`severity`, `timestamp`, `message`, `httpRequest`) when `OHM9996_CLOUD_PROVIDER=gcp` and OpenTelemetry is disabled.
- **Native OpenTelemetry Correlation**: Automatic `trace_id` and `span_id` attribute injection from active context spans into every log record (except when GCP container log mode is active).

### `pkg/logger`

Gin HTTP access logging middleware designed for production observability:

- **Comprehensive Request Metrics**: Automatically logs request duration/latency, client IP, HTTP method, URL path, query string, response status code, and response payload size in bytes. Query strings are included, so do not put secrets in URL parameters.
- **Google Cloud Logging Integration**: Automatically shapes HTTP access metrics into top-level Google Cloud Logging `httpRequest` objects when operating under GCP structured logging mode.
- **Trace Context Extraction**: Extracts trace and span IDs from Gin context values or the active OpenTelemetry span; W3C headers are reflected when tracing middleware has extracted them into that span.
- **Status-Based Log Leveling**: Assigns `INFO` for 2xx/3xx responses, `WARN` for 4xx client errors, and `ERROR` for 5xx server errors.
- **Path Filtering**: Exclude exact request paths such as health probes or metrics scrapers via configurable `SkipPaths`.

### `pkg/mongodb`

Managed client for MongoDB deployments using the official MongoDB Go driver v2 (`go.mongodb.org/mongo-driver/v2`):

- **Zero-Boilerplate Initialization**: Seamlessly reads and validates configuration from `OHM9996_MONGODB_*` environment variables.
- **Two-Phase Automatic TLS Fallback**: Attempts unencrypted connection first and automatically negotiates TLS if required by the remote cluster (e.g. MongoDB Atlas).
- **Google Cloud Firestore Compatibility**: Automatically detects `firestore.goog` endpoints and substitutes admin ping commands with dummy single-document reads.
- **Managed Connection Pool**: Configurable connection limits (`MaxPoolSize`, `MinPoolSize`), socket timeouts, and connect timeouts.
- **Health Verification**: Built-in `Ping(ctx)` method to verify live cluster connectivity during readiness checks.
- **Direct Handle & Raw Driver Access**: Provides `client.Database(...)` and `client.Collection(...)` helpers with fallback to default database, and `client.RawClient()` for transactions and change streams.
- **BSON Types & Serialization**: Re-exports ordered and unordered BSON documents, elements, and arrays as `mongodb.D`, `mongodb.E`, `mongodb.M`, and `mongodb.A`, with constructors and `mongodb.Marshal`/`mongodb.Unmarshal` helpers.

### `pkg/orm`

Provider-neutral typed SQL ORM whose SQL builder types are re-exported by `pkg/sqlbuilder`:

- **Typed Model Mapping**: Maps exported Go struct fields through `db` tags and requires each table type to provide `GetTableNameFor`.
- **Schema Metadata & DDL**: Builds validated table metadata for keys, identities, defaults, checks, indexes, and comments, then supports explicit schema management modes.
- **Typed Repositories**: Provides CRUD, named SQL callbacks, and memory-bounded read batching with bound query values.
- **Provider Contracts**: Integrates through consumer-supplied SQL dialect, executor, and schema-provider implementations; this package ships no concrete database driver or provider.
- **Transactions & Expressions**: Offers transaction-scoped writes and table-bound expression helpers for safe query composition.

### `pkg/sqlbuilder`

Re-exports the builder types, conditions, and SQL flavors used by `pkg/orm` as aliases of `huandu/go-sqlbuilder`. These aliases remain interchangeable with upstream types, so consumers can implement ORM dialects and callbacks without importing the upstream package directly.

```go
import "github.com/nawaphonOHM/whatever/v3/pkg/sqlbuilder"

func selectUser(builder *sqlbuilder.SelectBuilder, id int64) (string, []any) {
	builder.Select("id").From("users").Where(builder.Equal("id", id))
	return builder.BuildWithFlavor(sqlbuilder.PostgreSQL)
}
```

### `pkg/uuids`

Re-exports the common UUID types and helpers from `github.com/google/uuid`:

- **Interoperable UUID Type**: `uuids.UUID` is a type alias for `google/uuid.UUID`, so values and methods are interchangeable without conversion.
- **Zero and Maximum Values**: Call `uuids.Nil()` and `uuids.Max()` to obtain the all-zero and all-ones UUID values. These functions replace the previous exported variables; existing callers must add parentheses.
- **PostgreSQL ORM Support**: UUID fields continue to map to PostgreSQL `UUID` columns through the ORM's existing type mapping; use `uuids.NullUUID` for nullable values.
- **Generation & Parsing**: Generate random version 4 or in-house RFC 9562 time-ordered version 7 UUIDs, then parse and validate their string representations. UUIDs generated in the same millisecond are not guaranteed to sort in creation order.

```go
import (
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/pkg/uuids"
)

type User struct {
	Identity uuids.UUID `db:"identity"`
}

func (*User) GetTableNameFor(reflect.Type) string { return "users" }

func newUser() (*User, error) {
	identity, err := uuids.NewTimeOrdered()
	if err != nil {
		return nil, err
	}
	return &User{Identity: identity}, nil
}

func parseUserIdentity(value string) (uuids.UUID, error) {
	return uuids.Parse(value)
}
```

### `pkg/storage`

Unified cloud object storage client supporting AWS S3, Google Cloud Storage XML API, and generic S3-compatible providers:

- **Unified Abstract Contract**: Perform object uploads, downloads, deletions, metadata queries, and listings via the clean `Storage` interface.
- **Zero-Boilerplate Configuration**: Seamlessly loads and validates settings via `OHM9996_STORAGE_*` environment variables.
- **Structured Provider Detection**: Automatically classifies target endpoints into `ProviderAWS`, `ProviderGCS`, or `ProviderS3Compatible` returning structured detection metadata (`Provider`, `Host`, `Rule`, `Bucket`).
- **Diagnostic URL & Credential Sanitization**: Best-effort redaction of embedded basic auth credentials, session tokens, query strings, and fragments from logged endpoint strings.
- **Pre-signed URLs**: Generates pre-signed GET and PUT URLs with configurable expiration durations (up to 7 days).
- **Stream Handling & Multipart Uploads**: Buffers non-seekable streams and automatically utilizes multipart uploads for large payloads.
- **Startup Connectivity Probing**: Non-destructive `HeadBucket` reachability probe with graceful fallback to `ListObjectsV2` on `AccessDenied`/`Forbidden`/HTTP 403.
- **Defensive Error Handling**: Safe receiver checks returning standardized sentinel errors (`ErrObjectNotFound`, `ErrBucketNotFound`, `ErrAccessDenied`, `ErrNilClient`, `ErrNilConfig`, `ErrInvalidExpiry`).

### `pkg/testcontainers/azurite`

Testcontainers wrapper for running the Azurite Azure Storage emulator in integration tests; it exposes dynamically mapped Blob, Queue, and Table service URLs. Azurite does not implement S3—the separate S3Proxy fixture translates S3 requests to Azure Blob for the tagged storage integration tests.

### `pkg/testcontainers/firestore`

Dedicated Testcontainers integration for spinning up and tearing down ephemeral Google Cloud Firestore emulator instances in automated test suites without a pre-installed emulator; a Docker-compatible runtime is required:

- **Ephemeral Emulator Lifecycle**: Spin up isolated, throwaway Firestore emulator containers in Go tests using `firestore.Run(ctx, opts...)` and terminate them cleanly with `container.Terminate(ctx)`.
- **Dynamic Endpoint Introspection**: Resolve mapped external ports, host addresses, and connection URIs via `container.Port(ctx)`, `container.Host(ctx)`, and `container.URI(ctx)`.
- **Declarative Container Customization**: Configure custom Docker images (`WithImage`), Google Cloud project IDs (`WithProjectID`), Datastore compatibility mode (`WithDatastoreMode`), environment variables (`WithEnv`), and raw container customizers (`WithContainerOptions`).

### `pkg/testcontainers/mongodb`

Dedicated Testcontainers integration for spin-up and teardown of ephemeral MongoDB instances in automated test suites:

- **Ephemeral Container Lifecycle**: Spin up isolated, throwaway MongoDB containers in Go tests using `mongodb.Run(ctx, opts...)` and terminate them cleanly with `container.Terminate(ctx)`.
- **Preconfigured Managed Client**: Directly obtain a ready-to-use, ping-verified `*pkg/mongodb.Client` prewired with mapped host and port via `container.Client(ctx)`.
- **Dynamic Connection Introspection**: Resolve mapped external ports, host addresses, and full connection strings via `container.Port(ctx)`, `container.Host(ctx)`, and `container.ConnectionString(ctx)`.
- **Declarative Container Customization**: Configure custom Docker images (`WithImage`), replica set names (`WithReplicaSet`), default database initialization (`WithDatabase`), credentials (`WithUsername`, `WithPassword`), environment variables (`WithEnv`), and raw container customizers (`WithContainerOptions`).

### `pkg/testing/mongodb`

Ergonomic MongoDB testing client with programmatic options, connection string parsing, automated test teardown, and rich fixture management:

- **Dual Connection Modes**: Connect directly from URI strings (`ConnectURI`, `NewTestClientURI`) or programmatic functional options (`Connect`, `NewTestClient`) without mutating global environment variables.
- **Zero Process Termination**: Pure Go error returns with zero `os.Exit` hooks, ensuring clean test failure reporting.
- **Automated `testing.TB` Lifecycle**: `NewTestClient` and `NewTestClientURI` bind `client.Close` to `tb.Cleanup` for leak-free test teardown and fail fast with `tb.Fatalf`.
- **Database & Collection Fixtures**: High-utility helpers for test state isolation including `TruncateCollections`, `DropDatabase`, `DropCollection`, and `ListCollectionNames`.

---

## Quick Start

Get a high-performance HTTP REST microservice running with declarative routing, structured logging, and signal-driven graceful shutdown in just a few lines of code. The example uses the default CORS behavior and does not require a configuration file. To configure CORS, set one of the inline policy environment variables before starting the process, as described in [CORS & Blueprint Metadata](#cors--blueprint-metadata).

```go
package main

import (
	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

type Item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func main() {
	// 1. Declare API route endpoints and versioned group
	itemRoutes := &rest.RRestAPIRegistration{
		Version: 1,       // Generates /api/v1 prefix (/api/v1/items)
		Prefix:  "/items",
		Apis: []*rest.ExportableAPI{
			{
				Path:   "",
				Method: rest.GET,
				Handler: func(c rest.Context) rest.Response {
					items := []Item{
						{ID: "1", Name: "Widget"},
						{ID: "2", Name: "Gadget"},
					}
					logging.Info("Fetched item catalog", "count", len(items))
					return rest.OK(items, "Items retrieved successfully")
				},
			},
			{
				Path:   "/:id",
				Method: rest.GET,
				Handler: func(c rest.Context) rest.Response {
					id := c.Param("id")
					if id == "" {
						return rest.BadRequest("INVALID_ID", "Item ID is required")
					}
					return rest.OK(Item{ID: id, Name: "Widget"})
				},
			},
		},
	}

	// 2. Assemble the application blueprint
	bp := rest.NewBluePrint().
		WithAPIs(itemRoutes)

	// 3. Start the REST server
	// StartREST initializes Gin, binds OHM9996_ configuration, validates routes,
	// mounts health probes (/health, /ready), and manages graceful shutdown on SIGINT/SIGTERM.
	logging.Info("Starting REST service...")
	if err := rest.StartREST(bp); err != nil {
		logging.Fatal("Server terminated with error", "error", err)
	}
	logging.Info("Server exited cleanly")
}
```

---

## REST Routing & Blueprint API

The library utilizes a declarative routing paradigm built on top of `rest.BluePrint`, `rest.RRestAPIRegistration`, and `rest.ExportableAPI`. Rather than registering routes imperatively on a mutable router instance, domain packages declare their routing contracts as pure data structures. The engine then validates, computes canonical URLs, and mounts the entire tree into the underlying Gin engine during `rest.StartREST(bp)`.

### Blueprint & Server Middleware Pipeline

Application bootstrap is centered around `rest.BluePrint`, constructed via `rest.NewBluePrint()`. A blueprint encapsulates server metadata and registered API route groups:

| Blueprint Method | Description |
|---|---|
| `rest.NewBluePrint()` | Initializes an empty `*rest.BluePrint` builder |
| `bp.WithMeta(meta *rest.Meta)` | Assigns server metadata to the blueprint; deprecated CORS path metadata does not configure startup |
| `bp.WithAPIs(apis ...*rest.RRestAPIRegistration)` | Replaces the registered API route groups with the provided slice |
| `bp.AddAPIs(apis ...*rest.RRestAPIRegistration)` | Appends additional API route groups to the blueprint |
| `bp.Meta()` | Returns the configured `*rest.Meta` or `nil` |
| `bp.Apis()` | Returns a copy slice of all registered API route groups |

When `rest.StartREST(bp)` is invoked, it configures the underlying HTTP engine and automatically provisions an enterprise-grade middleware and lifecycle pipeline:

1. **OpenTelemetry Distributed Tracing**: Automatic tracing middleware (`otelmw.Middleware`) extracting W3C `traceparent` headers and instrumenting HTTP spans.
2. **Request ID Tracking**: Generates or propagates `X-Request-ID` headers across all requests via `middleware.RequestID()`.
3. **Structured HTTP Access Logging**: High-throughput access logger (`pkg/logger`) recording method, path, status, latency, client IP, and trace IDs (configurable via `OHM9996_SERVER_ENABLE_ACCESS_LOG`).
4. **Panic Recovery**: Robust recovery middleware (`middleware.Recovery()`) capturing unhandled panics and writing RFC 9457 Problem Details error responses.
5. **CORS Handling**: Attaches CORS middleware (`middleware.CORS()`) using the policy supplied through `OHM9996_SERVER_CORS_JSON` or `OHM9996_SERVER_CORS_YML_YAML` (disabled by default).
6. **Liveness & Readiness Probes**: Mounts reserved health check endpoints (`GET /health` and `GET /ready`) exempted from both `/api` and version prefixes.
7. **Runtime Profiling (pprof)**: Exposes profiling endpoints at `OHM9996_SERVER_PROFILE_PATH` when enabled (`OHM9996_SERVER_ENABLE_PROFILING=true`).
8. **Signal-Driven Graceful Shutdown**: Automatically captures `SIGINT` and `SIGTERM` signals and allows inflight requests to complete within `OHM9996_SERVER_SHUTDOWN_TIMEOUT`.

### Declarative Registration Model

An API group is defined by creating an instance of `*rest.RRestAPIRegistration`, which encapsulates an API version, a route prefix, and a slice of `*rest.ExportableAPI` endpoints:

```go
package users

import (
	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

// NewUserAPIs returns declarative API registrations for user endpoints.
func NewUserAPIs() *rest.RRestAPIRegistration {
	return &rest.RRestAPIRegistration{
		Version: 1,       // Generates /api/v1 prefix
		Prefix:  "/users", // Route group prefix: /api/v1/users
		Apis: []*rest.ExportableAPI{
			{
				Path:       "",
				Method:     rest.GET,
				Middleware: []rest.Middleware{authMiddleware},
				Handler:    listUsersHandler,
			},
			{
				Path:       "/:id",
				Method:     rest.GET,
				Middleware: []rest.Middleware{authMiddleware},
				Handler:    getUserHandler,
			},
			{
				Path:       "",
				Method:     rest.POST,
				Middleware: []rest.Middleware{authMiddleware, validateBodyMiddleware},
				Handler:    createUserHandler,
			},
			{
				Path:       "/:id",
				Method:     rest.DELETE,
				Middleware: []rest.Middleware{authMiddleware, adminOnlyMiddleware},
				Handler:    deleteUserHandler,
			},
		},
	}
}
```

To mount API groups into the server, initialize a blueprint with `rest.NewBluePrint()` and attach them via `WithAPIs` (replaces list) or `AddAPIs` (appends to list):

```go
bp := rest.NewBluePrint().WithAPIs(
	users.NewUserAPIs(),
	orders.NewOrderAPIs(),
	products.NewProductAPIs(),
)
```

### Route Deprecation (RFC 9745)

Mark a specific route and HTTP method as deprecated with `IsDeprecated` and an explicit `DeprecationDate`. Dates may be in the past or future; registration fails with `rest.ErrInvalidDeprecation` if the flag and date are inconsistent or the date is outside the supported structured-date range. An optional `DeprecationLink` advertises documentation and may also be configured without a date:

```go
import "time"

deprecationDate := time.Date(2026, time.December, 13, 0, 0, 0, 0, time.UTC)

deprecatedUserAPI := &rest.ExportableAPI{
	Path:            "/:id",
	Method:          rest.GET,
	IsDeprecated:    true,
	DeprecationDate: &deprecationDate,
	DeprecationLink: "https://docs.example.com/deprecations/users",
	Handler:         getUserHandler,
}
```

Responses from that route include `Deprecation: @<unix-seconds>` and, when configured, `Link: <URI>; rel="deprecation"`. The link is added as a separate `Link` value, preserving values already set by earlier middleware. Metadata applies only to the registered path and method; it does not automatically affect other methods, related routes, `/health`, or `/ready`. Route metadata runs after global middleware, so a global short-circuit (including a CORS preflight) or an unmatched request does not receive these headers. Endpoint middleware that aborts does receive them, though downstream code can override response headers.

For browser clients to read the values cross-origin, expose them through the existing CORS policy. Add both names to `expose-headers` in the YAML or JSON configured by `OHM9996_SERVER_CORS_YML_YAML` or `OHM9996_SERVER_CORS_JSON`:

```yaml
expose-headers:
  - Deprecation
  - Link
```

### HTTP Methods

The `pkg/rest` package exports typed integer constants for all standard HTTP methods:

| Method Constant | HTTP Verb | Description |
|---|---|---|
| `rest.GET` | `GET` | Retrieve resource representation |
| `rest.HEAD` | `HEAD` | Retrieve resource headers without body |
| `rest.POST` | `POST` | Create resource or execute operation |
| `rest.PUT` | `PUT` | Replace resource representation |
| `rest.PATCH` | `PATCH` | Apply partial modification to resource |
| `rest.DELETE` | `DELETE` | Remove resource |
| `rest.CONNECT` | `CONNECT` | Establish tunnel to server |
| `rest.OPTIONS` | `OPTIONS` | Describe communication options for resource |
| `rest.TRACE` | `TRACE` | Perform message loop-back test |

### API Registration Groups & Path Resolution

Full route paths are computed using a deterministic canonical resolution algorithm based on the registration's `Group`:

$$\text{FullPath} = \text{CalculateFullPath}(\text{Group}, \text{Version}, \text{Prefix}, \text{Path})$$

#### Supported API Groups:
1. **Standard Group (`rest.APIGroupStandard` or `""`)**:
   - Every non-reserved route is resolved as `/api[/v<N>]<prefix><path>`. If `Version > 0`, the version segment `/v<Version>` follows the mandatory `/api` prefix (e.g. `Version: 1` becomes `/api/v1`). If the prefix already starts with `/api` or `/v<Version>`, that leading token is not duplicated.
   - Default when `Group` is omitted for backward compatibility.
2. **Raw Group (`rest.APIGroupRaw`)**:
   - Directly uses `/<prefix><path>` without prepending `/api` and without injecting `/v<Version>` segments.
   - Useful for webhooks, root-level endpoints, or custom external routing schemes.
3. **Homogeneous Group Requirement & Validation**: The routing mode is defined directly on the registrations in the blueprint. All registration entries in a blueprint must share the same `Group` mode (`APIGroupStandard` or `APIGroupRaw`). Mixing standard and raw registrations causes server startup to fail immediately with `rest.ErrMixedAPIGroups`. Any unrecognized or improperly cased `Group` value causes server startup to fail immediately with `rest.ErrInvalidRegistrationGroup`.
4. **Path Normalization**: Leading slashes are added automatically if omitted, trailing slashes are trimmed (except for the root `/`), and redundant duplicate slashes (`//`) are normalized to a single slash (`/`).
5. **Reserved Route Exemption**: Internal framework health probes (`/health`, `/ready`) are never API- or version-prefixed and remain available at those exact paths across both groups.

#### Path Resolution Examples:

| Group | Version | Prefix | Endpoint Path | Resolved Full Path |
|---|---|---|---|---|
| `APIGroupStandard` | `1` | `"/items"` | `""` | `/api/v1/items` |
| `APIGroupStandard` | `1` | `"/items"` | `"/:id"` | `/api/v1/items/:id` |
| `APIGroupStandard` | `2` | `"orders"` | `"summary"` | `/api/v2/orders/summary` |
| `APIGroupStandard` | `1` | `"/v1/billing"` | `"/invoices"` | `/api/v1/billing/invoices` |
| `APIGroupStandard` | `0` | `"/webhooks"` | `"/stripe"` | `/api/webhooks/stripe` |
| `APIGroupStandard` | `0` | `""` | `"/ping"` | `/api/ping` |
| `APIGroupRaw` | `0` | `"/v1/custom"` | `"/hook"` | `/v1/custom/hook` |
| `APIGroupRaw` | `0` | `"/webhooks"` | `"/events"` | `/webhooks/events` |
| `APIGroupRaw` | `0` | `""` | `"/metrics-custom"` | `/metrics-custom` |
| `APIGroupRaw` | `0` | `"/ping"` | `""` | `/ping` |

### CORS & Blueprint Metadata

Custom Cross-Origin Resource Sharing (CORS) policies are supplied as literal configuration documents in environment variables. Choose either YAML or JSON:

```sh
export OHM9996_SERVER_CORS_YML_YAML='
allow-origins:
  - https://app.example.com
allow-methods:
  - GET
  - POST
allow-headers:
  - Content-Type
  - Authorization
'
```

```sh
export OHM9996_SERVER_CORS_JSON='{"allow-origins":["https://app.example.com"],"allow-methods":["GET","POST"],"allow-headers":["Content-Type","Authorization"]}'
```

The values are parsed directly as YAML or JSON documents and validated against the existing CORS schema. If both variables are set, JSON takes precedence; invalid JSON does not fall back to YAML. Unset, empty, or whitespace-only values are treated as absent. When neither contains a policy, the server logs at `INFO` and disables CORS. Invalid syntax, schema, or decoding logs a `WARN`, disables CORS, and does not prevent server startup. Configuration contents are not included in these log messages.

#### Migration from file paths

Move the contents of the old `.yaml`, `.yml`, or `.json` file into `OHM9996_SERVER_CORS_YML_YAML` or `OHM9996_SERVER_CORS_JSON` in the service's environment, deployment manifest, or secret/configuration manager. Do not set these variables to a file path: they must contain the document itself. `OHM9996_SERVER_CORS_PATH` and blueprint metadata methods `WithCorsPath` and `CorsPath` are deprecated; the methods remain available for source compatibility, but neither path-based setting configures server startup. With no valid environment policy, CORS remains disabled.

#### Schema Constraints & Rules
- **`allow-origins`**: Slice of origin URLs matching pattern `^https?://[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}(?:/.*)?$`. Note that while the schema allows optional path suffixes (`(?:/.*)?`), standard browser `Origin` request headers contain only `scheme://host[:port]` without paths; therefore, configured origins with path components will not match incoming browser origins at runtime. In addition, wildcards (`*`), raw `localhost`, and port numbers (e.g. `:3000`) are not allowed by the schema pattern.
- **`allow-methods`**: Slice/array of uppercase HTTP method strings from the schema enum (`GET`, `POST`, `PUT`, `DELETE`, `HEAD`, `OPTIONS`, `CONNECT`, `TRACE`). Must be an array of strings (e.g. `["GET", "POST"]` in JSON or a YAML list as shown in the example above). Note: Supplying a scalar string (e.g. `"GET"`) is rejected with a schema validation error (`Invalid type. Expected: array, given: string`), which is a breaking change from legacy scalar formats. `PATCH` is not present in the schema enum.
- **`allow-headers`**: Slice of header names from the schema enum (e.g. `Content-Type`, `Authorization`, `Accept`, `Origin`, `X-Request-ID`). Header names are case-sensitive.
- **`request-headers` & `request-methods`**: Optional schema fields representing client preflight request headers and methods (`Access-Control-Request-*`). `request-methods` accepts an array of uppercase HTTP method strings from the same schema enum as `allow-methods` (scalar strings are rejected). These fields are validated against the schema, but have **NO runtime effect** on server CORS response headers (CORS response headers are controlled exclusively by `allow-*` fields).
- **Caching & `Vary: Origin`**: When CORS is enabled with a non-wildcard origin list, every response includes `Vary: Origin` so shared caches cannot mix allowed and disallowed origin results. Matching origins are echoed in `Access-Control-Allow-Origin`; disallowed origins still omit all `Access-Control-Allow-*` headers. Disabled CORS emits neither allow headers nor `Vary: Origin`.

### Middleware Pipeline

Middlewares in `pkg/rest` have the signature:

```go
type Middleware = func(Context)
```

Middlewares are registered per endpoint in the `Middleware` slice of `rest.ExportableAPI`. When a request is received, the middleware pipeline executes in sequential order before the endpoint `Handler`:

```go
func authMiddleware(c rest.Context) {
	token := c.GetHeader("Authorization")
	if token == "" {
		// Middleware can inspect headers or context state
		return
	}
}

api := &rest.ExportableAPI{
	Path:       "/profile",
	Method:     rest.GET,
	Middleware: []rest.Middleware{authMiddleware, auditLogMiddleware},
	Handler: func(c rest.Context) rest.Response {
		return rest.OK(map[string]string{"status": "authenticated"})
	},
}
```

### Preflight Route Validation & Safeguards

When `rest.StartREST(bp)` is invoked, it validates the entire route graph before starting the HTTP listener. If any rule is violated, the server fails fast and returns a sentinel error:

| Sentinel Error | Cause | Remediation |
|---|---|---|
| `rest.ErrNilBluePrint` | A `nil` blueprint was passed to `rest.StartREST` | Pass a valid `*rest.BluePrint` initialized via `rest.NewBluePrint()` |
| `rest.ErrNilRegistration` | An element of the registrations slice is `nil` | Ensure all elements in `bp.Apis()` are non-nil |
| `rest.ErrNilAPI` | An element of `reg.Apis` is `nil` | Ensure all `*rest.ExportableAPI` pointers in `reg.Apis` are non-nil |
| `rest.ErrNilHandler` | An API entry has a `nil` handler function | Supply a valid `func(rest.Context) rest.Response` handler |
| `rest.ErrInvalidMethod` | An unknown HTTP method constant was provided | Use a valid constant (`rest.GET`, `rest.POST`, etc.) |
| `rest.ErrReservedPath` | A route conflicts with `/health` or `/ready` | Change the route path; `/health` and `/ready` are reserved for framework health probes |
| `rest.ErrDuplicateRoute` | Two or more APIs share the same HTTP method and resolved path | Resolve overlapping route paths or methods across registration groups |
| `rest.ErrMixedAPIGroups` | Blueprint contains registrations mixing `standard` and `raw` groups | Use either `rest.APIGroupStandard` or `rest.APIGroupRaw` consistently across all registrations |
| `rest.ErrInvalidRegistrationGroup` | A registration specifies an invalid `Group` value | Set `Group` to `rest.APIGroupStandard`, `rest.APIGroupRaw`, or leave empty |

---

## Request Context (`rest.Context`)

Every route handler and middleware receives a `rest.Context` interface, which wraps the underlying HTTP request and provides safe, high-level accessors for URL parameters, query strings, headers, form values, payload binding, and context state.

### URL Parameters & Request Metadata

| Method | Return Type | Description |
|---|---|---|
| `c.Param(key string)` | `string` | Retrieves a named URL path parameter (e.g. `/:id` -> `c.Param("id")`) |
| `c.FullPath()` | `string` | Returns the matched route pattern template (e.g. `"/api/v1/users/:id"`) |
| `c.ClientIP()` | `string` | Resolves the client IP address considering proxy headers |
| `c.ContentType()` | `string` | Returns the `Content-Type` header of the incoming request |

### Query Parameters

| Method | Return Type | Description |
|---|---|---|
| `c.Query(key string)` | `string` | Returns the query parameter value, or `""` if absent |
| `c.DefaultQuery(key, defaultValue string)` | `string` | Returns the query value, or `defaultValue` if absent |
| `c.QueryArray(key string)` | `[]string` | Returns all values for a repeated query parameter (`?tag=a&tag=b`) |
| `c.QueryMap(key string)` | `map[string]string` | Returns map query parameters (`?filter[name]=john&filter[status]=active`) |

### Form Parameters

| Method | Return Type | Description |
|---|---|---|
| `c.PostForm(key string)` | `string` | Returns a form parameter from POST, PUT, or PATCH request bodies |
| `c.DefaultPostForm(key, defaultValue string)` | `string` | Returns the form value, or `defaultValue` if empty |
| `c.PostFormArray(key string)` | `[]string` | Returns a slice of form values for a repeated form key |
| `c.PostFormMap(key string)` | `map[string]string` | Returns form values as a map for nested form fields |

### Headers & Cookies

| Method | Return Type | Description |
|---|---|---|
| `c.GetHeader(key string)` | `string` | Retrieves the value of a request header (e.g. `c.GetHeader("Authorization")`) |
| `c.Cookie(name string)` | `(string, error)` | Retrieves the value of a named cookie, or returns `http.ErrNoCookie` |

### Request Binding

The `rest.Context` interface provides declarative model binding using standard struct tags (`json`, `form`, `uri`, `header`, `binding`):

| Method | Description |
|---|---|
| `c.ShouldBindJSON(obj any) error` | Unmarshals a JSON request body into a pointer struct |
| `c.ShouldBindQuery(obj any) error` | Binds URL query string parameters into a pointer struct (`form` tag) |
| `c.ShouldBindURI(obj any) error` | Binds URL path parameters into a pointer struct (`uri` tag) |
| `c.ShouldBindHeader(obj any) error` | Binds HTTP request headers into a pointer struct (`header` tag) |
| `c.ShouldBind(obj any) error` | Automatically chooses binding engine based on HTTP Method and Content-Type |
| `c.BindJSON(obj any) error` | Binds JSON and writes HTTP 400 Bad Request to Gin context on validation failure |
| `c.BindQuery(obj any) error` | Binds query parameters and sets HTTP 400 on error |
| `c.BindURI(obj any) error` | Binds URI parameters and sets HTTP 400 on error |
| `c.BindHeader(obj any) error` | Binds request headers and sets HTTP 400 on error |
| `c.Bind(obj any) error` | Binds request body and sets HTTP 400 on error |

> **Best Practice**: Prefer `ShouldBind*` methods in your handlers so you can return customized RFC 9457 Problem Details envelopes (via `rest.BadRequest`) rather than generic 400 responses.

### Typed Context Values

For values injected into the context by upstream middlewares, `rest.Context` provides type-safe retrieval helpers:

| Method | Return Type | Description |
|---|---|---|
| `c.Get(key string)` | `(any, bool)` | Retrieves a raw value by key and indicates if it exists |
| `c.MustGet(key string)` | `any` | Retrieves a raw value or panics if the key is missing |
| `c.GetString(key string)` | `string` | Retrieves value as `string` (or `""` if absent) |
| `c.GetBool(key string)` | `bool` | Retrieves value as `bool` (or `false` if absent) |
| `c.GetInt(key string)` | `int` | Retrieves value as `int` (or `0` if absent) |
| `c.GetInt64(key string)` | `int64` | Retrieves value as `int64` (or `0` if absent) |
| `c.GetUint(key string)` | `uint` | Retrieves value as `uint` (or `0` if absent) |
| `c.GetUint64(key string)` | `uint64` | Retrieves value as `uint64` (or `0` if absent) |
| `c.GetFloat64(key string)` | `float64` | Retrieves value as `float64` (or `0.0` if absent) |
| `c.GetTime(key string)` | `time.Time` | Retrieves value as `time.Time` |
| `c.GetDuration(key string)` | `time.Duration` | Retrieves value as `time.Duration` |
| `c.GetStringSlice(key string)` | `[]string` | Retrieves value as `[]string` |
| `c.GetStringMap(key string)` | `map[string]any` | Retrieves value as `map[string]any` |
| `c.GetStringMapString(key string)` | `map[string]string` | Retrieves value as `map[string]string` |
| `c.GetStringMapStringSlice(key string)` | `map[string][]string` | Retrieves value as `map[string][]string` |

### Complete Handler Example

```go
package users

import (
	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

type CreateUserRequest struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
	Role  string `json:"role"`
}

type UserURIParams struct {
	ID string `uri:"id" binding:"required"`
}

func CreateUserHandler(c rest.Context) rest.Response {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return rest.BadRequest("INVALID_PAYLOAD", "Request body validation failed", err.Error())
	}

	// Read optional query parameter with default fallback
	sendWelcome := c.DefaultQuery("notify", "true") == "true"

	// Read header
	tenantID := c.GetHeader("X-Tenant-ID")

	user := map[string]any{
		"id":        "usr_12345",
		"name":      req.Name,
		"email":     req.Email,
		"tenant_id": tenantID,
		"notified":  sendWelcome,
	}

	return rest.Created(user, "User created successfully")
}

func GetUserHandler(c rest.Context) rest.Response {
	var uri UserURIParams
	if err := c.ShouldBindURI(&uri); err != nil {
		return rest.BadRequest("INVALID_URI", "Invalid user ID in path")
	}

	if uri.ID != "123" {
		return rest.NotFound("USER_NOT_FOUND", "No user found with the provided ID", map[string]string{
			"user_id": uri.ID,
		})
	}

	return rest.OK(map[string]string{"id": uri.ID, "name": "Alice"})
}
```

---

## Standardized Response Envelopes

Every route handler returns a `rest.Response`. The library automatically serializes responses with appropriate HTTP headers, status codes, and uniform JSON structures conforming to industry standards.

### Response Interface

```go
type Response interface {
	StatusCode() int
	Write(c *gin.Context)
}
```

### Success Responses

The library provides constructor helpers for standard HTTP success statuses:

| Helper Function | HTTP Status | Description |
|---|---|---|
| `rest.OK(data any, message ...string)` | `200 OK` | Standard success response with data payload |
| `rest.Created(data any, message ...string)` | `201 Created` | Resource creation response |
| `rest.NoContent()` | `204 No Content` | Empty success response without body |
| `rest.JSON(statusCode int, data any, message ...string)` | `statusCode` | Generic JSON success response with custom status code |

#### Success Response JSON Schema

Success responses produce a JSON envelope with `data`, `timestamp` (RFC 3339 format), `message`, and `success` fields:

```json
{
  "success": true,
  "data": {
    "id": "1",
    "name": "Widget",
    "price": 29.99
  },
  "message": "Item retrieved successfully",
  "timestamp": "2026-09-28T12:00:00Z"
}
```

For client unmarshaling and type-safe testing, the generic `rest.SuccessResponse[T]` (and its alias `rest.Envelope[T]`) is exported:

```go
type SuccessResponse[T any] struct {
	Data      T         `json:"data,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	Message   string    `json:"message,omitempty"`
	Success   bool      `json:"success"`
}
```

### RFC 9457 Problem Details

For error handling, the framework implements [RFC 9457 (Problem Details for HTTP APIs)](https://datatracker.ietf.org/doc/html/rfc9457) with `Content-Type: application/problem+json`.

| Helper Function | HTTP Status | Default Title |
|---|---|---|
| `rest.BadRequest(code, detail string, details ...any)` | `400 Bad Request` | `"Bad Request"` |
| `rest.Unauthorized(code, detail string, details ...any)` | `401 Unauthorized` | `"Unauthorized"` |
| `rest.Forbidden(code, detail string, details ...any)` | `403 Forbidden` | `"Forbidden"` |
| `rest.NotFound(code, detail string, details ...any)` | `404 Not Found` | `"Not Found"` |
| `rest.InternalServerError(code, detail string, details ...any)` | `500 Internal Server Error` | `"Internal Server Error"` |
| `rest.Error(statusCode int, code, detail string, details ...any)` | `statusCode` | Standard HTTP text for `statusCode` |

#### Problem Details Schema & Fields

| Field | Type | Description |
|---|---|---|
| `type` | `string` | Problem type URI (defaults to `"about:blank"`) |
| `title` | `string` | Short, human-readable summary of the HTTP problem |
| `status` | `int` | HTTP status code integer |
| `code` | `string` | Machine-readable application error code (e.g. `"INVALID_PAYLOAD"`, `"USER_NOT_FOUND"`) |
| `detail` | `string` | Human-readable explanation specific to this occurrence of the problem |
| `instance` | `string` | Request URI path that originated the error (automatically extracted from request) |
| `details` | `any` | Optional structured error metadata (e.g. field validation errors, debug context) |

#### Problem Details Example

When returning an error from a handler:

```go
return rest.BadRequest(
	"VALIDATION_FAILED",
	"The submitted registration payload contains invalid fields",
	map[string]string{
		"email": "must be a valid corporate email address",
		"password": "must be at least 12 characters long",
	},
)
```

The response is rendered as:

```http
HTTP/1.1 400 Bad Request
Content-Type: application/problem+json

{
  "type": "about:blank",
  "title": "Bad Request",
  "status": 400,
  "code": "VALIDATION_FAILED",
  "detail": "The submitted registration payload contains invalid fields",
  "instance": "/api/v1/users/register",
  "details": {
    "email": "must be a valid corporate email address",
    "password": "must be at least 12 characters long"
  }
}
```

---

## Structured Logging (`pkg/logging` & `pkg/logger`)

The library provides a two-layer logging architecture: `pkg/logging` provides package-level structured logging on top of standard library `log/slog` driven by `OHM9996_LOGGING_*` and `OHM9996_CLOUD_PROVIDER` environment variables with extended severity levels (`TRACE`, `FATAL`), native Google Cloud Logging LogEntry JSON formatting, and automatic OpenTelemetry trace correlation, while `pkg/logger` provides pre-configured Gin HTTP access logging middleware with latency tracking, client IP resolution, GCP `httpRequest` payload formatting, and status-based log level escalation.

### Package-Level Logging API (`pkg/logging`)

`pkg/logging` exposes a clean, minimal package-level facade. Consuming packages invoke logging helpers directly without requiring manual instantiation or configuration wiring:

- **Context-Aware Logging**: `logging.TraceContext`, `logging.DebugContext`, `logging.InfoContext`, `logging.WarnContext`, `logging.ErrorContext`, `logging.FatalContext`
- **Context-Free Logging**: `logging.Trace`, `logging.Debug`, `logging.Info`, `logging.Warn`, `logging.Error`, `logging.Fatal`
- **Dynamic & Attr Logging**: `logging.Log(ctx, level, msg, args...)` and `logging.LogAttrs(ctx, level, msg, attrs...)`
- **Configuration & Reinitialization**: `logging.ResetDefault()`

```go
package main

import (
	"context"
	"log/slog"

	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
)

func main() {
	// Standard structured logging with key-value pairs
	logging.Info("Application initialized", "version", "1.0.0", "env", "production")
	logging.Warn("Rate limit threshold approached", "client_ip", "192.168.1.50")
	logging.Error("Database query failed", "error", "connection refused")

	// Context-aware logging (automatically injects active OpenTelemetry trace_id and span_id)
	ctx := context.Background()
	logging.InfoContext(ctx, "User authenticated successfully", "user_id", "usr_123")
	logging.ErrorContext(ctx, "Payment transaction declined", "transaction_id", "txn_554")

	// Fine-grained attribute logging
	logging.LogAttrs(ctx, logging.LevelInfo, "Order placed",
		slog.String("order_id", "ord_9981"),
		slog.Float64("amount", 49.99),
	)

	// Fatal logging (logs at FATAL level and exits process)
	// logging.Fatal("Fatal configuration error encountered")
}
```

### Log Severity Levels

The package defines strongly typed log severity levels extending standard `log/slog` levels:

| Level Constant | String Value | Underlying `slog.Level` Value | Description |
|---|---|---|---|
| `logging.LevelTrace` | `"TRACE"` | `-8` | High-volume granular diagnostic information |
| `logging.LevelDebug` | `"DEBUG"` | `-4` | Detailed debugging and troubleshooting messages |
| `logging.LevelInfo` | `"INFO"` | `0` | General informational operational events |
| `logging.LevelWarn` | `"WARN"` | `4` | Non-critical warnings and recovered conditions |
| `logging.LevelError` | `"ERROR"` | `8` | Actionable runtime failures and operational errors |
| `logging.LevelFatal` | `"FATAL"` | `12` | Critical unrecoverable failures; invokes exit handler |

### Output Formats & Serialization

Logging format is controlled by the `OHM9996_LOGGING_FORMAT` environment variable (`text` or `json`):

- **Text Format (`OHM9996_LOGGING_FORMAT=text`, default)**: Human-readable key-value pairs formatted for local development and console output:
  ```text
  time=2026-10-04T00:00:00.123456Z level=INFO msg="Order payment processed" trace_id=4bf92f3577b34da6a3ce929d0e0e4736 span_id=00f067aa0ba902b7 order_id=ord_9981 amount=49.99 currency=USD
  ```

- **JSON Format (`OHM9996_LOGGING_FORMAT=json`)**: Machine-readable single-line JSON records formatted for log ingestion systems (Datadog, Elasticsearch, Grafana Loki, CloudWatch):
  ```json
  {
    "time": "2026-10-04T00:00:00.123456Z",
    "level": "INFO",
    "msg": "Order payment processed",
    "trace_id": "4bf92f3577b34da6a3ce929d0e0e4736",
    "span_id": "00f067aa0ba902b7",
    "order_id": "ord_9981",
    "amount": 49.99,
    "currency": "USD"
  }
  ```

*(Note: When Google Cloud Logging JSON format is active via `OHM9996_CLOUD_PROVIDER=gcp` with OpenTelemetry disabled, `OHM9996_LOGGING_FORMAT` is ignored and logs are always formatted as GCP LogEntry JSON).*

### Google Cloud Logging JSON Format

When running microservices inside Google Cloud Platform (e.g. Cloud Run, Google Kubernetes Engine (GKE), Google Compute Engine) without OpenTelemetry distributed tracing, container logs emitted to standard output/stderr are ingested directly by the Google Cloud Logging agent. The library provides dedicated, zero-configuration Google Cloud Logging `LogEntry` JSON formatting to ensure logs are natively parsed, indexed, and queryable in Google Cloud Logs Explorer.

#### Activation Conditions & Precedence

GCP structured JSON logging is activated automatically when both of the following criteria are met:
1. **GCP Cloud Provider**: `OHM9996_CLOUD_PROVIDER=gcp` (case-insensitive, whitespace-trimmed, e.g. `gcp` or `GCP`).
2. **OpenTelemetry Disabled or Inactive**: Evaluated in the following strict order of precedence:
   - **Trace Correlation Override**: If `OHM9996_LOGGING_DISABLE_TRACE_CORRELATION=true`, trace correlation is disabled and GCP mode is enabled.
   - **Explicit OTel Flag**: If `OHM9996_OTEL_ENABLED` is set and parseable as a boolean, `false` enables GCP mode, while `true` suppresses GCP mode (even if no SDK tracer provider is registered).
   - **Initialization-Time Tracer Provider Fallback**: If `OHM9996_OTEL_ENABLED` is unset or unparseable, the detector checks whether an active OpenTelemetry SDK `*sdktrace.TracerProvider` is registered in `otel.GetTracerProvider()` at the moment the logger is first initialized. If no SDK tracer provider is registered at initialization time, OpenTelemetry is considered unconfigured and GCP mode is activated.

*Eager Package Initialization & Client-Only Applications*:
Logger initialization and `slog.SetDefault()` configuration occur eagerly upon package load (`init()`). Consequently, even client-only applications (e.g., workers or background jobs importing only `pkg/mongodb` or `pkg/storage` without `pkg/rest` or explicit `pkg/logging` calls) immediately configure structured logging and emit pure GCP `LogEntry` JSON records from container startup.

*Dynamic Central Default Delegation*:
The internal worker engine (`internal/logging/central.DefaultWorker()`) dynamically delegates to Go's standard library `slog.Default()`. All client lifecycle events and diagnostic messages emitted by MongoDB and Storage clients route seamlessly through the configured `GCPHandler`.

*Client Lifecycle & Abnormal Exit Structured Attributes*:
MongoDB and Storage client initialization events (`initializing mongodb client`, `resolving mongodb connection options`, `mongodb ping succeeded`, `initializing storage client`) and abnormal exits (`failed to connect to storage; exiting abnormally`) emit native top-level structured attribute fields (`host`, `port`, `protocol`, `database`, `auth_source`, `tls`, `uuid_representation`, `provider`, `bucket`, `region`, `endpoint`, `use_path_style`, `error`, `exit_flag: "ExitAbnormal"`) alongside standard GCP `severity` (`INFO`, `ERROR`), UTC RFC3339 `timestamp`, and `message`.

*Runtime Environment Changes*:
Because environment configuration is loaded eagerly at package initialization, if environment variables (such as `OHM9996_CLOUD_PROVIDER` or `OHM9996_LOGGING_LEVEL`) are modified dynamically in application code at runtime (e.g., inside `main()`), call `logging.ResetDefault()` to re-evaluate the environment and reconfigure `slog.SetDefault()`.

*Client-Only Import Behavior Note*:
In non-GCP mode, importing client-only packages (`pkg/mongodb`, `pkg/storage`) now eagerly initializes `core.Default()`, installing the configured `OHM9996_LOGGING_*` handler (such as standard structured text or JSON) into `slog.SetDefault()`. This is an intentional behavior update ensuring process-wide consistency across all client libraries, rather than leaving Go's unconfigured standard library text logger active.

*Format Override & Trace Correlation Handling*:
- **Format Override**: `OHM9996_LOGGING_FORMAT` is ignored; output is always formatted as single-line GCP `LogEntry` JSON.
- **Trace Correlation Bypass**: In GCP mode, handler execution uses `GCPHandler` directly without wrapping in `TraceHandler`. Consequently, automatic context trace injection via `logging.*Context` calls is bypassed (custom attributes or middleware trace fields passed explicitly remain standard top-level JSON fields).

#### Top-Level Schema Fields

| JSON Field | Type | Description |
|---|---|---|
| `severity` | `string` | Standard GCP log severity string (`DEBUG`, `INFO`, `WARNING`, `ERROR`, `CRITICAL`) |
| `timestamp` | `string` | Log timestamp formatted in UTC RFC 3339 / RFC 3339Nano (`2026-10-30T16:45:00.123456789Z`), replacing slog default `time` |
| `message` | `string` \| `object` \| `array` | Log message payload. Valid JSON strings (`{...}` or `[...]`) are automatically parsed and embedded as native JSON objects/arrays; plain text strings remain strings |
| `httpRequest` | `object` | Structured HTTP request metadata capturing `requestMethod`, `requestUrl`, `status`, `latency`, `userAgent`, `remoteIp`, `responseSize`, and `protocol`. Populated when the log message is `"HTTP Request"`, `"http_request"`, or `"gin"` (case-insensitive), or when an explicit `httpRequest` / `http_request` group attribute is supplied. Both paths apply only at the root handler level (without `WithGroup`) |
| `logging.googleapis.com/sourceLocation` | `object` | Source code location (`file`, `line`, `function`) emitted when `OHM9996_LOGGING_ADD_SOURCE=true` |
| `*` (custom attributes) | `any` | Additional structured attributes passed to log calls are preserved as top-level JSON fields with collision disambiguation |

#### Attribute Collision Disambiguation

Top-level attribute collisions are resolved automatically using deterministic naming conventions:
- **Reserved Top-Level Keys**: If a custom attribute key collides with a reserved GCP key (`severity`, `timestamp`, `message`, `httpRequest`), it is renamed to `custom_<key>` (e.g. `custom_severity`, `custom_message`). If `custom_<key>` is also occupied, an incrementing index is appended (`custom_<key>_1`, `custom_<key>_2`).
- **Duplicate Custom Keys**: If duplicate custom attribute keys are provided within record attributes, subsequent occurrences are disambiguated by appending an indexed suffix (`<key>_1`, `<key>_2`, etc.).

#### Severity Mapping

Standard log levels map directly to Google Cloud Logging severities emitted in output logs:

| Application Log Level | GCP Log Severity | Description |
|---|---|---|
| `TRACE` (level -8) | `DEBUG` | Fine-grained diagnostic events |
| `DEBUG` (level -4) | `DEBUG` | Debugging and troubleshooting records |
| `INFO` (level 0) | `INFO` | Standard operational events |
| `WARN` / `WARNING` (level 4) | `WARNING` | Non-fatal warnings and recovered errors |
| `ERROR` (level 8) | `ERROR` | Actionable errors and failures |
| `FATAL` (level 12) | `CRITICAL` | Critical unrecoverable errors |

#### Automatic JSON Message Detection

Log messages passed as strings are inspected:
- If a message is a valid JSON object or JSON array, it is parsed and embedded natively as a structured JSON object or array under the `message` field, eliminating double-encoding and escaping.
- If a message is plain text or invalid JSON, it is rendered as a clean JSON string under `message`.

#### Example Outputs

*(Note: JSON keys in emitted output are serialized according to standard Go JSON map ordering; field ordering below is arranged for readability).*

**1. Operational Event with Plain Text Message:**
```json
{
  "severity": "INFO",
  "timestamp": "2026-10-30T16:45:00.123456789Z",
  "message": "User session established",
  "user_id": "usr_1001",
  "tenant": "acme-corp"
}
```

**2. Structured Event with Embedded JSON Payload:**
```go
logging.Info(`{"event": "order_created", "order_id": "ord_9981", "amount": 49.99}`, "environment", "production")
```
Emits:
```json
{
  "severity": "INFO",
  "timestamp": "2026-10-30T16:45:00.123456789Z",
  "message": {
    "event": "order_created",
    "order_id": "ord_9981",
    "amount": 49.99
  },
  "environment": "production"
}
```

**3. HTTP Access Log with `httpRequest` Object:**
```json
{
  "severity": "INFO",
  "timestamp": "2026-10-30T16:45:00.123456789Z",
  "message": "HTTP Request",
  "httpRequest": {
    "requestMethod": "GET",
    "requestUrl": "/api/v1/items?limit=10",
    "status": 200,
    "latency": "0.015s",
    "userAgent": "Mozilla/5.0 (compatible; Googlebot/2.1)",
    "remoteIp": "192.168.1.50",
    "responseSize": 1024,
    "protocol": "HTTP/1.1"
  },
  "request_id": "c1f7a2d4-3e91-4d7a-8b60-845189f76a5e"
}
```

**4. Error Log with Source Location (`OHM9996_LOGGING_ADD_SOURCE=true`):**
```json
{
  "severity": "ERROR",
  "timestamp": "2026-10-30T16:45:00.123456789Z",
  "message": "Database query failed",
  "error": "connection refused",
  "logging.googleapis.com/sourceLocation": {
    "file": "/app/internal/store/db.go",
    "line": "42",
    "function": "github.com/nawaphonOHM/whatever/v3/internal/store.Query"
  }
}
```

**5. MongoDB Client Startup Lifecycle Event:**
```json
{
  "severity": "INFO",
  "timestamp": "2026-10-30T16:45:00.123456789Z",
  "message": "initializing mongodb client",
  "host": "localhost",
  "port": 27017,
  "protocol": "mongodb",
  "database": "app_db"
}
```

**6. Storage Client Abnormal Termination Event:**
```json
{
  "severity": "ERROR",
  "timestamp": "2026-10-30T16:45:00.123456789Z",
  "message": "failed to connect to storage; exiting abnormally",
  "error": "connection refused",
  "exit_flag": "ExitAbnormal"
}
```

### OpenTelemetry Trace Correlation

When using any `*Context` logging function (`logging.InfoContext`, `logging.ErrorContext`, etc.), trace metadata is extracted and appended automatically:

- **Active OTel Span Context**: Extracts `trace_id` and `span_id` from `trace.SpanFromContext(ctx)` when a valid OpenTelemetry span exists.
- **Context Fallback Keys**: If no active span is found, checks for typed context keys (`trace_id`, `span_id`) in context values.
- **Automatic Enablement**: Enabled by default; can be disabled across the application by setting `OHM9996_LOGGING_DISABLE_TRACE_CORRELATION=true`.

*(Note: Automatic trace correlation via `TraceHandler` is bypassed when Google Cloud Logging JSON format is active (`OHM9996_CLOUD_PROVIDER=gcp` with OpenTelemetry disabled). In GCP mode, trace attributes provided explicitly by HTTP middleware or caller attributes are emitted as plain top-level JSON fields).*

### HTTP Access Logging Middleware (`pkg/logger`)

The `pkg/logger` package provides pre-built Gin middleware for HTTP access logging with automatic correlation to OpenTelemetry distributed traces:

```go
import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/pkg/logger"
)

// Attach default request logging middleware (uses slog.Default())
engine.Use(logger.Logger())

// Or attach with a specific slog.Logger instance
engine.Use(logger.WithLogger(slog.Default()))

// Or attach with custom configuration (e.g. skipping noisy health checks)
engine.Use(logger.WithConfig(&logger.Config{
	Logger:    slog.Default(),
	SkipPaths: []string{"/health", "/ready", "/metrics"},
}))

// Helper to extract request ID from context or X-Request-ID header
engine.GET("/ping", func(c *gin.Context) {
	reqID := logger.GetRequestID(c) // checks c.Get(logger.RequestIDKey) or c.GetHeader(logger.HeaderXRequestID)
	c.JSON(200, gin.H{"request_id": reqID})
})
```

#### Captured Access Log Attributes:

| Log Attribute | Type | Description |
|---|---|---|
| `request_id` | `string` | Unique request identifier extracted from `X-Request-ID` header or Gin context |
| `method` | `string` | HTTP request method (`GET`, `POST`, `PUT`, etc.) |
| `path` | `string` | URL request path |
| `query` | `string` | Raw URL query string |
| `status` | `int` | HTTP response status code |
| `latency_ms` | `int64` | Request execution duration in milliseconds |
| `latency` | `time.Duration` | Precise execution duration (e.g. `1.245ms`, `45.2µs`) |
| `client_ip` | `string` | Client IP address resolved through trusted proxy headers |
| `user_agent` | `string` | Client `User-Agent` header value |
| `bytes_out` | `int` | Size of written HTTP response body in bytes |
| `trace_id` | `string` | Active OpenTelemetry trace ID (32-hex character string) |
| `span_id` | `string` | Active OpenTelemetry span ID (16-hex character string) |
| `errors` | `string` | Detailed error string if Gin errors (`c.Errors`) occurred during execution |

#### Status-Based Severity Escalation:
- **`5xx` Server Errors** $\rightarrow$ Logged at **`slog.LevelError`**
- **`4xx` Client Errors** $\rightarrow$ Logged at **`slog.LevelWarn`**
- **`1xx` / `2xx` / `3xx` Success & Redirects** $\rightarrow$ Logged at **`slog.LevelInfo`**

#### Google Cloud Logging Integration

When the application runs in Google Cloud Platform mode (`OHM9996_CLOUD_PROVIDER=gcp` with OpenTelemetry disabled), `pkg/logger` seamlessly adapts to the GCP structured format:

- **Consolidated `httpRequest` Object**: The middleware emits `"HTTP Request"` log records, which automatically consolidates flat HTTP attributes (`method`, `request_url` / `path`, `status`, `latency`, `client_ip`, `user_agent`, `bytes_out`, `protocol`) into the top-level `httpRequest` object conforming to Google Cloud Logging LogEntry expectations.
- **Explicit `httpRequest` Emission in Application Code**: Custom handlers can also emit structured `httpRequest` objects either by using a recognized log message (`"HTTP Request"`, `"http_request"`, or `"gin"`, case-insensitive) or by supplying an explicit `slog.Group("httpRequest", ...)` / `slog.Group("http_request", ...)` attribute group. Both paths apply only at the root logger level: when the logger has been derived with handler-level `WithGroup`, neither the recognized message nor the explicit group is mapped into `httpRequest`.
- **Duration Formatting**: Latency is formatted as seconds with fractional precision and trailing `s` (e.g., `"0.015s"`).
- **Clean JSON Payload**: Redundant flat HTTP attributes are excluded from the outer JSON payload, while contextual attributes like `request_id` and Gin `errors` remain top-level fields.
- **Severity Alignment**: HTTP status codes map directly to GCP severity levels: `5xx` $\rightarrow$ `ERROR`, `4xx` $\rightarrow$ `WARNING`, and `1xx`/`2xx`/`3xx` $\rightarrow$ `INFO`.

**Middleware Logger Binding & Standalone Usage**:
The Gin middleware helper `logger.Logger()` (and `logger.WithConfig` when `Logger` is nil) binds to `slog.Default()` upon instantiation. Because the logging engine initializes eagerly at package import time, `slog.Default()` is already configured with `GCPHandler` (or the configured `OHM9996_*` handler) when configuring custom Gin engines. If a custom logger is required, pass it explicitly via `logger.WithLogger(...)`.

---

## Distributed Tracing & Observability

The library provides native, zero-configuration OpenTelemetry distributed tracing and observability living within `internal/opentelemetry`. When enabled, incoming HTTP requests are automatically tracked as server spans, injected with semantic attributes, and propagated across downstream distributed services.

### OpenTelemetry Architecture

```
Incoming HTTP Request
       │
       ▼ (Extract W3C traceparent / baggage)
┌─────────────────────────────────────────────────────────┐
│  otelmw.Middleware                                      │
│  - Starts OpenTelemetry Span: "GET /api/v1/users/:id"   │
│  - Sets HTTP semantic attributes & Client IP            │
│  - Injects trace_id / span_id into context & response   │
└────────────────────────────┬────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────┐
│  Application Handler / Business Logic                   │
│  - logging.InfoContext(ctx, "Fetching user profile")    │
│    -> (Log record automatically includes trace_id)      │
└────────────────────────────┬────────────────────────────┘
                             │
                             ▼ (Inject W3C traceparent into response headers)
┌─────────────────────────────────────────────────────────┐
│  Span Finished (BatchSpanProcessor -> OTLP Exporter)    │
│  - gRPC / HTTP to OpenTelemetry Collector / Jaeger      │
└─────────────────────────────────────────────────────────┘
```

### Tracer Provider Initialization

During server bootstrap (`rest.StartREST`), the runtime initializes the global `sdktrace.TracerProvider` via `provider.InitTracerProvider(ctx, cfg)`:

- **Batch Processing**: Configures `sdktrace.NewBatchSpanProcessor` to buffer and asynchronously flush spans to the OTLP exporter.
- **Resource Composition**: Enriches all trace data with service name, application version, host identifier, and telemetry SDK metadata.
- **Graceful Flush**: Returns a `ShutdownFunc` callback registered into the server lifecycle to ensure all buffered spans are flushed during graceful shutdown.

### Exporter Protocols & Transports

The telemetry exporter sends traces to an OpenTelemetry Collector or compatible backend (Jaeger, Grafana Tempo, Datadog) via `OHM9996_OTEL_EXPORTER_OTLP_ENDPOINT` (defaults to `localhost:4317`) and `OHM9996_OTEL_EXPORTER_OTLP_PROTOCOL`:

| Protocol Key | Transport | Typical OTLP Port | Description |
|---|---|---|---|
| `grpc` | OTLP / gRPC | `4317` | High-performance binary transport over gRPC (supports `host:port` or `grpc://`) |
| `http` or `http/protobuf` | OTLP / HTTP (Protobuf) | `4318` | Standard OTLP over HTTP with Protobuf binary payload |
| `http/json` | OTLP / HTTP (JSON) | `4318` | OTLP over HTTP with JSON payload |

*Note: The environment variable `OHM9996_OTEL_EXPORTER_OTLP_ENDPOINT` defaults to `localhost:4317` regardless of the selected protocol.*

TLS security is configured via `OHM9996_OTEL_INSECURE` (defaults to `true` for local development and Kubernetes in-cluster mesh networks).

### Sampling Strategies

Trace sampling is configured via `OHM9996_OTEL_SAMPLE_RATE` (float value from `0.0` to `1.0`):

- **Parent-Based Sampling**: The tracer wraps the sampling algorithm in `sdktrace.ParentBased(...)`. If an upstream caller has already sampled a trace, downstream child spans in this microservice will always be sampled to maintain trace continuity.
- **Sampling Ratio Bounds**:
  - `1.0` (Default): 100% trace sampling (`sdktrace.AlwaysSample`).
  - `0.0`: Tracing disabled unless forced by upstream parent (`sdktrace.NeverSample`).
  - `0.0 < rate < 1.0`: Ratio-based sampling (`sdktrace.TraceIDRatioBased(rate)`).

### Resource Detection & Attributes

Every trace emitted contains standard OpenTelemetry Resource attributes identifying the service:

- `service.name`: Configured via `OHM9996_OTEL_SERVICE_NAME` (defaults to `whatever-service`).
- `service.version`: Set to application version (`1.0.0`).
- `host.name`: Automatically detected local host machine name (`resource.WithHost()`).
- `telemetry.sdk.*`: OpenTelemetry Go SDK version and language information.

### W3C Distributed Context Propagation

The provider registers a global composite text map propagator conforming to W3C specifications:
1. **W3C Trace Context (`traceparent`, `tracestate`)**: Transmits 128-bit trace IDs, 64-bit parent span IDs, and trace sampling flags across HTTP network boundaries.
2. **W3C Baggage (`baggage`)**: Propagates arbitrary contextual key-value pairs across service graphs.

The HTTP tracing middleware extracts incoming W3C headers on request entry and automatically injects them into outgoing response headers (`c.Writer.Header()`).

### HTTP Tracing Middleware

The framework engine installs `otelmw.Middleware(cfg)` on the Gin pipeline to record execution telemetry:

- **Span Naming**: Automatically names spans after HTTP method and matched route template (e.g. `GET /api/v1/users/:id`).
- **Semantic Attributes**:
  - `http.method`: HTTP method (`GET`, `POST`, `PUT`, `DELETE`, etc.)
  - `http.target`: Full request URI path with query string (e.g. `/api/v1/items?category=books`)
  - `client.address`: Client IP address
  - `http.route`: Matched parameterized route pattern
  - `http.status_code`: Response HTTP status code integer
- **Error Recording & Status**: If the handler encounters errors (`c.Errors`) or returns an HTTP status code $\ge 500$, the span status is set to `codes.Error` and the error description is attached to the span event log.
- **Skip Paths**: Framework health endpoints (`/health`, `/ready`) and any paths listed in `OHM9996_OTEL_SKIP_PATHS` bypass span creation to prevent collector flooding.

---

## Reserved Framework Endpoints

The framework pre-registers dedicated operational endpoints for container orchestration (Kubernetes, AWS ECS, Nomad), health monitoring, performance profiling, and Prometheus metrics scraping.

### Liveness Probe (`GET /health`)

The liveness probe verifies that the Go application process is alive and responsive to HTTP requests:

```http
GET /health HTTP/1.1
Host: localhost:8080
```

#### Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "status": "up",
    "timestamp": "2026-09-28T12:00:00Z",
    "version": "1.0.0"
  },
  "timestamp": "2026-09-28T12:00:00Z"
}
```

### Readiness Probe (`GET /ready`)

The readiness probe verifies that the HTTP server is ready to accept incoming production traffic:

```http
GET /ready HTTP/1.1
Host: localhost:8080
```

#### Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "status": "ready",
    "timestamp": "2026-09-28T12:00:00Z",
    "version": "1.0.0"
  },
  "timestamp": "2026-09-28T12:00:00Z"
}
```

### Runtime Profiling & Metrics

#### 1. Runtime Profiling (`GET /debug/pprof/*`)
Configured via `OHM9996_SERVER_ENABLE_PROFILING=true` at `OHM9996_SERVER_PROFILE_PATH` (defaults to `/debug/pprof`). When enabled, developers can inspect CPU profiles, heap allocations, goroutine stacks, and mutex contention:

```bash
# Analyze live heap memory profile
go tool pprof http://localhost:8080/debug/pprof/heap

# Capture 30-second CPU profile
go tool pprof http://localhost:8080/debug/pprof/profile?seconds=30

# Inspect active goroutine stack traces
curl http://localhost:8080/debug/pprof/goroutine?debug=1
```

#### 2. Prometheus Metrics (`GET /metrics`)
Configured via `OHM9996_SERVER_ENABLE_METRICS=true`. When enabled, standard runtime metrics (goroutines, GC pauses, memory allocations, thread counts) and HTTP metrics are exposed for scraping by Prometheus or OpenTelemetry Collector agents.

### Collision Protection Guarantees

The framework strictly protects reserved framework endpoints. During `rest.StartREST(bp)` startup, preflight validation scans all declared routes in the blueprint:
- If any application endpoint attempts to register on `/health` or `/ready`, startup aborts immediately and returns `rest.ErrReservedPath`.
- Probe paths are excluded from API versioning prefixes and bypass request access logging and distributed tracing by default.

---

## MongoDB Client (`pkg/mongodb`)

The `pkg/mongodb` package encapsulates MongoDB connection establishment, connection pooling, two-phase TLS negotiation, and lifecycle management while directly exposing official driver `*mongo.Database` and `*mongo.Collection` types for zero-overhead querying.

### Connecting & Lifecycle

Consuming applications connect to MongoDB using `mongodb.Connect(ctx)`. The library reads and validates `OHM9996_MONGODB_*` environment variables, requires `OHM9996_MONGODB_HOST`, performs a mandatory ping and collection/document probe during startup, and manages the underlying connection pool. Both checks run before the client is returned; neither can be disabled:

```go
package database

import (
	"context"
	"log"
	"time"

	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
)

func InitMongoDB(ctx context.Context) (*mongodb.Client, func()) {
	client, err := mongodb.Connect(ctx)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	cleanup := func() {
		disconnectCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.Disconnect(disconnectCtx); err != nil {
			log.Printf("Failed to gracefully disconnect MongoDB: %v", err)
		}
	}

	return client, cleanup
}
```

### Two-Phase Automatic TLS Fallback

`mongodb.Connect(ctx)` implements an automated TLS connection strategy:

1. **Initial Attempt**: For standard MongoDB endpoints, the client first attempts a connection without TLS and validates it with the mandatory ping and collection/document probe.
2. **TLS Fallback**: If the first attempt reports a recognized TLS-related transport error, the client retries with TLS enabled. Google Cloud Firestore MongoDB-compatible endpoints connect directly with TLS.
3. **Failure Handling**: A failed final attempt routes structured diagnostics through the central logger and triggers abnormal exit handling; the underlying error is returned if the exit hook returns.

### Startup Connectivity Verification

`mongodb.Connect(ctx)` always performs an active ping and collection/document probe before returning a client. For standard MongoDB endpoints, it lists collections in the configured database, selects one at random when available, and issues `FindOne`; when there are no collections, it probes the `probe` collection. If either check fails, the connection is closed and the error is returned (and connection failures invoke the abnormal exit hook).

For Google Cloud Firestore MongoDB-compatible endpoints (containing `firestore.goog`), the client uses a `FindOne` read on the `ping` collection instead of the MongoDB ping command; `mongo.ErrNoDocuments` counts as a successful connectivity check.

There is no configuration switch to bypass startup verification. Applications can additionally invoke `client.Ping(ctx)` on demand (for example, inside readiness probes or background pollers).

### ObjectIDs

Use `mongodb.ObjectID` in models and generate or parse IDs without importing the MongoDB driver:

```go
package model

import (
	"fmt"

	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
)

type User struct {
	ID mongodb.ObjectID `bson:"_id,omitempty"`
}

func newUser() User {
	return User{ID: mongodb.NewObjectID()}
}

func parseUserID(hex string) (mongodb.ObjectID, error) {
	id, err := mongodb.ObjectIDFromHex(hex)
	if err != nil {
		return mongodb.ObjectID{}, fmt.Errorf("parse user ID: %w", err)
	}
	return id, nil
}
```

### BSON Helpers & Serialization

`mongodb.D`, `mongodb.E`, `mongodb.M`, and `mongodb.A` alias the driver's ordered document, document element, unordered document map, and array types. Use `mongodb.NewD`, `mongodb.NewE`, `mongodb.NewM`, and `mongodb.NewA` to construct them without importing the driver; the no-argument `NewD`, `NewM`, and `NewA` calls return non-nil empty values. `mongodb.Marshal` uses the driver's default BSON registry, and `mongodb.Unmarshal` decodes into a non-nil pointer.

```go
package model

import "github.com/nawaphonOHM/whatever/v3/pkg/mongodb"

func bsonRoundTrip() error {
	var roles mongodb.A = mongodb.NewA("admin", "editor")
	var roleElement mongodb.E = mongodb.NewE("roles", roles)
	var ordered mongodb.D = mongodb.NewD(roleElement)
	var unordered mongodb.M = mongodb.NewM()
	unordered["profile"] = ordered

	data, err := mongodb.Marshal(unordered)
	if err != nil {
		return err
	}
	var decoded mongodb.M
	return mongodb.Unmarshal(data, &decoded)
}
```

### Database & Collection Handles

The managed client resolves default database names and exposes database and collection handles. Collection operations can use the public `mongodb.Collection` alias without importing the driver package:

```go
package repository

import (
	"context"

	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
)

type User struct {
	ID    string `bson:"_id,omitempty"`
	Email string `bson:"email"`
	Name  string `bson:"name"`
}

type UserRepository struct {
	client *mongodb.Client
}

func NewUserRepository(client *mongodb.Client) *UserRepository {
	return &UserRepository{client: client}
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	// Access collection using configured default database (OHM9996_MONGODB_DATABASE)
	coll := r.client.Collection("users")

	var user User
	err := coll.FindOne(ctx, mongodb.M{"email": email}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) RecordAudit(ctx context.Context, entry mongodb.M) error {
	// Explicitly target a specific database override ("audit_db")
	coll := r.client.Collection("audit_logs", "audit_db")

	_, err := coll.InsertOne(ctx, entry)
	return err
}

func (r *UserRepository) CustomDatabase(ctx context.Context) error {
	// Obtain a direct *mongo.Database handle (uses default database if omitted)
	db := r.client.Database("reporting_db")
	_ = db
	return nil
}
```

- **Default Database Fallback**: Calling `client.Database()` or `client.Collection("users")` without specifying a database name automatically targets the default database configured via `OHM9996_MONGODB_DATABASE`.
- **Database Overrides**: Passing a database name parameter (`client.Database("custom_db")` or `client.Collection("users", "custom_db")`) explicitly targets the specified database.
- **Nil Safety**: Operations invoked on an uninitialized client return `nil` collections/databases without panicking.

### Readiness & Health Verification

Use `client.Ping(ctx)` to verify cluster connectivity with primary read preference (`readpref.Primary()`), ideal for Kubernetes readiness probes (`/ready`) and health checks:

```go
// Sends a primary read-preference ping command to the MongoDB cluster
if err := client.Ping(ctx); err != nil {
	log.Printf("MongoDB health check failed: %v", err)
}
```

### Raw Driver Access

When advanced MongoDB features are needed—such as multi-document transactions, client sessions, change streams, or GridFS—use `client.RawClient()` to obtain the underlying official `*mongo.Client`:

```go
rawClient := client.RawClient()
session, err := rawClient.StartSession()
if err != nil {
	return err
}
defer session.EndSession(ctx)
```

### Termination Hooks & Sentinel Errors

When required MongoDB configuration (such as `OHM9996_MONGODB_HOST`) is missing, `mongodb.Connect` logs a diagnostic and triggers graceful exit handling (`os.Exit(0)` by default). Connection or startup-verification failures trigger abnormal exit handling (`os.Exit(1)` by default). The configurable exit hook can be intercepted in tests; if it returns, the connection error is returned to the caller:

```go
// Override the process termination hook during tests (returns previous hook)
prevExit := mongodb.SetExitFunc(func(code int) {
	// Custom exit logic or test assertion
})
defer mongodb.SetExitFunc(prevExit)
```

The package exports standard sentinel errors:
- `mongodb.ErrNilClient`: Returned when attempting operations on an uninitialized client instance (`"mongodb client is not initialized"`).
- `mongodb.ErrNilConfig`: Returned when internal configuration resolving is nil (`"mongodb config cannot be nil"`).
- `mongodb.ErrNoDocuments`: Sentinel error aliasing `mongo.ErrNoDocuments`, indicating that a query returned no documents (`"mongo: no documents in result"`).

---

## Cloud Object Storage (`pkg/storage`)

The `pkg/storage` package provides a unified, production-ready cloud object storage client supporting Amazon Web Services (AWS) S3, Google Cloud Storage (via S3 XML API interoperability), and generic S3-compatible backends (such as MinIO, LocalStack, and Ceph).

Consuming applications interact exclusively with clean public APIs (`pkg/storage`), while configuration, validation, cloud provider detection, and AWS SDK options configuration remain encapsulated in `internal/storage/*`.

### Connecting & Lifecycle

Initialize storage connectivity via `storage.Connect(ctx, opts...)` or `storage.ConnectWithConfig(ctx, cfg, opts...)`. `Connect` loads settings from `OHM9996_STORAGE_*` environment variables (with fallback to `.env`/`configs/.env`); `ConnectWithConfig` uses the supplied configuration. Both detect the cloud provider and construct the underlying AWS SDK v2 client. A startup bucket connectivity probe runs by default and can be skipped with `storage.WithSkipProbe(true)`:

```go
package main

import (
	"context"
	"log"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

func main() {
	ctx := context.Background()

	// Connect using environment variables (OHM9996_STORAGE_*)
	client, err := storage.Connect(ctx)
	if err != nil {
		log.Fatalf("Failed to connect to storage: %v", err)
	}

	// Use client operations
	_ = client
}
```

### Automatic Cloud Provider Detection (Internal Architecture)

When resolving target endpoints, `OHM9996_STORAGE_ENDPOINT` takes precedence over `OHM9996_STORAGE_BUCKET_URL`. URLs without an explicit scheme default to `https://`. Hostnames are normalized (lowercased, trailing dots trimmed), and provider classification is evaluated internally via `detector.Detect(endpoint, bucketURL)` returning structured `detector.Detection` metadata:

```go
type Detection struct {
	Provider contracts.Provider // contracts.ProviderAWS, ProviderGCS, or ProviderS3Compatible
	Host     string             // Normalized inspected hostname
	Rule     string             // Deterministic classification rule matched
	Bucket   string             // Extracted virtual-hosted bucket subdomain (if present)
}
```

Endpoints are evaluated deterministically in the following priority order:

| Rule Constant | Rule Identifier | Matched Provider | Target Pattern & Behavior |
| --- | --- | --- | --- |
| `RuleDefaultAWS` | `"default_aws"` | `ProviderAWS` (`"aws"`) | Triggered when both `Endpoint` and `BucketURL` are empty strings. Uses AWS SDK v2 default regional endpoints. |
| `RuleGCSHostname` | `"gcs_hostname"` | `ProviderGCS` (`"gcs"`) | Matches Google Cloud Storage XML API hostnames ending with or matching standard suffixes (`storage.googleapis.com`, `storage.googleapis`, `stroage.googleapis.com`, `stroage.googleapis`, `commondatastorage.googleapis.com`, `storage.cloud.google.com`), regional pattern `[<bucket>.]storage.<region>.rep.googleapis.com`, or Private Service Connect pattern `[<bucket>.]storage[-<name>].p.googleapis.com` (including `stroage` typo variants). Configures S3 XML interoperability mode with HMAC credentials and path-style addressing. Unrelated Google Cloud hostnames (e.g., `logging.rep.googleapis.com`, `compute.p.googleapis.com`, `bigquery.googleapis.com`) fall back to `s3_compatible_fallback`. |
| `RuleAWSHostname` | `"aws_hostname"` | `ProviderAWS` (`"aws"`) | Matches native AWS S3 endpoints where **both** criteria are met: (1) hostname ends with an AWS domain suffix (`.amazonaws.com`, `.amazonaws.com.cn`, or `.api.aws`), and (2) contains an S3 service label (`s3`, `s3-*`, or `s3express-*`) preceding the AWS suffix, with only permitted tail labels (`dualstack`, `fips`, `vpce`, or a standard AWS region pattern like `us-east-1`) allowed between them. Uses default AWS SDK virtual-hosted addressing (`OHM9996_STORAGE_USE_PATH_STYLE=true` forces path-style). Non-S3 AWS service hostnames (e.g., EC2, ELB, API Gateway) fall back to `s3_compatible_fallback`. |
| `RuleS3CompatibleFallback` | `"s3_compatible_fallback"` | `ProviderS3Compatible` (`"s3-compatible"`) | Fallback rule matched for all other custom endpoints and bucket URLs (e.g., MinIO `http://localhost:9000`, LocalStack `http://localhost:4566`, Wasabi, Cloudflare R2, Ceph, custom internal endpoints, or non-S3 AWS/GCS service endpoints). Automatically enforces path-style addressing and custom endpoint routing. |

#### Virtual-Hosted Bucket Subdomain Extraction

When connecting to multi-tenant cloud providers (AWS S3 and GCS), the internal helper `detector.BucketSubdomain(host)` extracts the virtual-hosted bucket prefix from the hostname if present:
- **AWS S3**: Extracts bucket prefix preceding the S3 service label (e.g., `https://mybucket.s3.us-east-1.amazonaws.com` -> bucket `"mybucket"`, `https://mybucket.s3express-use1-az4.us-east-1.amazonaws.com` -> bucket `"mybucket"`, `https://mybucket.bucket.vpce-1a2b-3c4d.s3.us-east-1.vpce.amazonaws.com` -> bucket `"mybucket"`). Base service endpoints (e.g., `s3.amazonaws.com`, `vpce-1a2b-3c4d.s3.us-east-1.vpce.amazonaws.com`) return an empty bucket string.
- **Google Cloud Storage**: Extracts bucket prefix preceding standard suffixes, regional suffixes, or PSC suffixes (e.g., `https://mybucket.storage.googleapis.com` -> bucket `"mybucket"`, `https://mybucket.storage.us-central1.rep.googleapis.com` -> bucket `"mybucket"`, `https://mybucket.storage-psc.p.googleapis.com` -> bucket `"mybucket"`). Base endpoints (e.g., `storage.googleapis.com`, `storage.us-central1.rep.googleapis.com`) return an empty bucket string.

### URL Sanitization & Security Redaction (Internal Helpers)

To protect sensitive credentials and query parameters in internal diagnostic logs and traces, `internal/storage/urlutil` (wrapped via `internal/storage/client/url_sanitize.go`) provides shared URL scheme validation and best-effort URL sanitization routines:
- **Best-Effort Credential Redaction**: Redacts embedded userinfo credentials (`user:secret@` -> stripped) on valid absolute URLs and standard schemeless hosts.
- **Query & Fragment Stripping**: Strips URL query strings (`?token=secret...`) and URL fragments (`#ref`) while preserving scheme, hostname, port, and path hierarchy (`https://user:pass@minio.internal:9000/bucket?token=123#frag` -> `https://minio.internal:9000/bucket`).
- **Schemeless URL Support**: Safely scrubs standard and complex schemeless URLs (including queries or fragments containing scheme delimiters, e.g. `user:pass@host:9000/x?r=a://b` -> `host:9000/x`) without adding undesired default schemes.
- **Fail-Closed Security on Ambiguous / Malformed Inputs**: Ambiguous or malformed inputs—including single-slash schemes (`https:/user:pass@host`), protocol-relative URLs (`//user:pass@host`), empty-authority strings (`https:////user:pass@host`), path pseudo-schemes (`a/b://user:pass@host`), or invalid whitespace—fail safely and return `<unparseable>`.
- **Sanitized Error Messaging**: Configuration validation and detection errors never echo userinfo, query strings, fragments, or non-numeric port text (e.g., `invalid URL format`, `invalid scheme format`, `invalid port in URL: must be numeric`). They may still name the offending scheme of an unsupported-scheme error (`unsupported URL scheme "ftp"`) or a numeric out-of-range port.
- **Compatibility Note (Malformed URL Rejection)**: `ParseTarget`, `Detect`, and `Config.Validate` reject malformed input shapes (such as single-slash schemes like `https:/host`, bare `http`/`https` hosts, colon-terminated hosts, and nested `scheme://userinfo@host` inside a path). Legitimate endpoints are unaffected, including IPv6 literals (`[::1]:9000`, `http://[::ffff:127.0.0.1]:9000`) and `@` or `%40` inside URL paths (`https://proxy.example.com/s3/a@b/`). For log output, the sanitizer may still print `<unparseable>` for URLs with a literal `@` in the path.
- **Known Limitations & Caveats**: Path-based secrets or authentication tokens embedded directly within URL path segments or non-standard token formats outside standard URL userinfo and query parameters are not recognized by URL parsers and are not redacted. Underlying network/probe error text and multi-tenant path-mismatch errors are not sanitized and may include provider details or the configured bucket/path; do not put secrets in URL paths. See the [storage compatibility and security release notes](docs/storage-compatibility-release-notes.md) for the full caveats.

### Modular Connection Pipeline & Compatibility Diagnostics

Client initialization in `internal/storage/client` decomposes connection handling across specialized pipeline stages (validation, provider classification, client construction, compatibility evaluation, and startup probing).

#### Diagnostic & Lifecycle Log Events

Initialization emits structured log records at `Info` and `Debug` levels:
- `evaluating storage provider detection` (`DEBUG`): Logs sanitized endpoints, inspected host, matched detection rule, and extracted bucket subdomains.
- `initializing storage client` (`INFO`): Reports start of client initialization with effective operational settings (`provider`, `bucket`, `region`, `endpoint`, `use_path_style`, `checksum_mode`).
- `storage client compatibility configuration` (`DEBUG`): Exposes multi-cloud compatibility behaviors (e.g. `suppress_unsolicited_trailers_for_gcs`, `enforced_path_style_for_provider`, `explicit_checksum_configuration`).
- `storage client initialization complete` (`INFO`): Reports successful client initialization after startup probing succeeds.

For detailed pipeline architecture, full diagnostic field schemas, and compatibility behavior constants, see [the storage package reference](pkg/storage/README.md#connection-lifecycle-diagnostics--startup-probing) and [storage compatibility release notes](docs/storage-compatibility-release-notes.md).

### Object Operations & Stream Management

The `Storage` contract provides unified lifecycle operations:

```go
// 1. PutObject (upload data from any io.Reader)
// RequestTimeout bounds the whole upload operation (including multipart);
// configure RequestTimeout generously for large payloads or use pre-signed URLs.
putOut, err := client.PutObject(ctx, storage.PutObjectInput{
	Key:         "reports/annual.pdf",
	Body:        pdfReader,
	ContentType: "application/pdf",
})

// Convenience builder for byte slices
input := storage.NewPutObjectBytes("my-bucket", "data.json", jsonBytes, "application/json")
_, err = client.PutObject(ctx, input)

// 2. GetObject (retrieve payload stream and metadata)
// RequestTimeout only bounds header arrival; caller owns Body and must Close it.
getOut, err := client.GetObject(ctx, storage.GetObjectInput{
	Key: "reports/annual.pdf",
})
if err != nil {
	log.Fatalf("Download failed: %v", err)
}
defer getOut.Body.Close()

// Or read and close safely via helper utility:
data, err := storage.ReadAllBody(getOut)

// 3. DeleteObject
_, err = client.DeleteObject(ctx, storage.DeleteObjectInput{
	Key: "reports/annual.pdf",
})

// 4. HeadObject & Exists
exists, err := client.Exists(ctx, "", "reports/annual.pdf")
headOut, err := client.HeadObject(ctx, storage.HeadObjectInput{
	Key: "reports/annual.pdf",
})

// 5. ListObjects (with prefix and delimiter)
listOut, err := client.ListObjects(ctx, storage.ListObjectsInput{
	Prefix:    "reports/",
	Delimiter: "/",
	MaxKeys:   100,
})
```

### Pre-signed URLs

Generate pre-signed GET and PUT URLs with configurable expiration durations (up to 7 days, falling back to default when `ExpiresIn` is 0):

```go
// Pre-signed GET (download) URL (passing 0 uses configured default OHM9996_STORAGE_PRESIGN_EXPIRY)
getPresigned, err := client.PresignGetObject(ctx, storage.PresignGetObjectInput{
	Key:       "reports/annual.pdf",
	ExpiresIn: 30 * time.Minute,
})

// Pre-signed PUT (upload) URL
// When ContentType is set, the uploading client must send the returned Headers unchanged in the PUT request.
putPresigned, err := client.PresignPutObject(ctx, storage.PresignPutObjectInput{
	Key:         "uploads/avatar.jpg",
	ContentType: "image/jpeg",
	ExpiresIn:   15 * time.Minute,
})
```

### Connectivity Probing & Readiness

`storage.Connect(ctx)` and `storage.ConnectWithConfig(ctx, cfg)` automatically perform a non-destructive reachability probe on the default bucket (`HeadBucket`, with automatic fallback to single-key `ListObjectsV2` when `HeadBucket` returns `ErrAccessDenied`, mapped from Smithy/API error codes `AccessDenied`, `Forbidden`, `403` or HTTP 403 status code). Probing is bounded by `OHM9996_STORAGE_PING_TIMEOUT` (`PingTimeout`, default `5s`) and can be bypassed via `storage.WithSkipProbe(true)`.

Applications can also invoke `client.Ping(ctx)` on demand for Kubernetes readiness probes (`/ready`).

### Termination Hooks & Sentinel Errors

Process exit behavior during initialization:
- **Missing mandatory configuration** (`OHM9996_STORAGE_BUCKET` via `Connect` / `config.LoadConfig`): Dispatches graceful termination via `central.ExitWithGraceful`, logging diagnostic and invoking `exitFunc(0)`.
- **Startup connectivity probe failure** (when probing is enabled): Dispatches abnormal termination via `central.ExitWithAbnormal`, logging error details (with call stack snapshot) and invoking `exitFunc(1)` synchronously. The underlying error is returned to the caller only if the exit hook is intercepted or returns. *(Note: URL sanitization applies to endpoint/bucket URL attributes; raw error text attached to the abnormal exit record is not sanitized).*
- **Configuration validation or client build errors** passed to `ConnectWithConfig`: Returns an error directly to the caller without invoking exit hooks.

For complete abnormal exit mechanics and hook interception details, see [pkg/storage/README.md#error-handling--process-exit-semantics](pkg/storage/README.md#error-handling--process-exit-semantics).

The process exit hook can be intercepted during testing or within process supervisors:

```go
prevExit := storage.SetExitFunc(func(code int) {
	// Custom exit logic or test assertion
})
defer storage.SetExitFunc(prevExit)
```

The package exports standard sentinel errors:
- `storage.ErrObjectNotFound`: Returned when the requested object key does not exist.
- `storage.ErrBucketNotFound`: Returned when the target bucket does not exist.
- `storage.ErrNilClient`: Returned when invoking operations on an uninitialized client instance.
- `storage.ErrNilConfig`: Returned when configuration is nil.
- `storage.ErrAccessDenied`: Returned when the storage service rejects the request (mapped from API error codes `AccessDenied`, `Forbidden`, `403` or HTTP 403).
- `storage.ErrInvalidExpiry`: Returned when pre-signed URL expiration is negative or exceeds 7 days.

## Typed SQL ORM (pkg/orm)

`pkg/orm` is a provider-neutral typed ORM facade. Its builder types are re-exported through [`pkg/sqlbuilder`](#pkgsqlbuilder), whose aliases preserve compatibility with `huandu/go-sqlbuilder`. The ORM maps Go structs to validated table metadata, offers repository CRUD and named SQL callbacks, and leaves dialect and database execution details to consumer-supplied contracts.

### Model Mapping

ORM model fields must be exported and have a valid `db` tag; use `db:"-"` to exclude a field. Each model type implements `GetTableNameFor(reflect.Type) string`; the method receives the underlying struct type and may return a qualified name such as `app.users`. Each table-name component is validated and quoted separately.

### Table Builder & DDL Metadata

`orm.NewTable(&Model{}).Build()` validates the model mapping and returns immutable `orm.Metadata`. Builder methods describe primary keys, identity generation, nullability, column types and defaults, CHECK constraints, indexes, and comments. Integer primary keys are not generated automatically; declare identity fields with `orm.IdentityAlways` or `orm.IdentityByDefault` when needed.

```go
package data

import (
	"context"
	"reflect"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
)

type User struct {
	ID   int64  `db:"id"`
	Name string `db:"name"`
	Age  int    `db:"age"`
}

func (*User) GetTableNameFor(reflect.Type) string { return "users" }

func configureUsers(ctx context.Context, executor orm.Executor, dialect orm.Dialect, provider orm.Provider) error {
	users, err := orm.NewTable(&User{}).
		PrimaryKey("ID").Identity("ID", orm.IdentityByDefault).
		NotNull("Name").Index("ix_users_age", "Age").Build()
	if err != nil {
		return err
	}

	repository, err := orm.NewRepository(executor, dialect, users)
	if err != nil {
		return err
	}
	_ = repository

	session, err := orm.ApplyDDL(ctx, provider, users)
	if err != nil {
		return err
	}
	return session.Close(ctx)
}
```

### Repository CRUD & Named Callbacks

`orm.Repository` supports `Insert`, `FindByKey`, `FindAll`, `Update`, `DeleteByKey`, `RunQuery`, and `RunExec`. `FindByKey` and `DeleteByKey` take a partly filled model containing every non-zero primary-key value; composite keys follow the declared `PrimaryKey` order. A missing `FindByKey` result returns `orm.ErrNotFound`.

Register named query, update, delete, or insert callbacks on the table builder with `Query`, `Update`, `Delete`, or `Insert`. Each callback receives a dialect-specific SQL builder and runtime parameters and returns SQL plus arguments. Execute named reads with `RunQuery`, named writes with `RunExec` and the matching `orm.FunctionUpdate`, `orm.FunctionDelete`, or `orm.FunctionInsert` kind. CRUD values are bound as arguments, and identifiers are quoted from validated metadata.

### Safe Expressions

`orm.Expressions(metadata, dialect, &builder.Cond)` binds comparison and regular-expression helpers to a single table. Compose helper-created conditions with `And` or `Or` and apply them using `OhmWhere`; raw builder WHERE clauses are not accepted, and query values remain bound arguments.

```go
import (
	"regexp"

	"github.com/nawaphonOHM/whatever/v3/pkg/orm"
	"github.com/nawaphonOHM/whatever/v3/pkg/sqlbuilder"
)

builder := sqlbuilder.PostgreSQL.NewSelectBuilder()
builder.Select("id").From("users")
set := orm.Expressions(metadata, client.Dialect(), &builder.Cond)
condition := set.Like1("name", regexp.MustCompile("^A"))
query, args := set.OhmWhere(builder)(condition).Build()
```

### DDL Modes

`orm.ApplyDDL(ctx, provider, tables...)` applies the configured mode and returns a session. Use `orm.ApplyDDLWithMode` to select a mode directly in code.

| Mode | Startup behavior |
|---|---|
| `none` | Does not inspect or modify the database. |
| `validate` | Compares columns, types, nullability, identity mode, default presence, primary-key columns, CHECK names, index columns/uniqueness/method/predicate presence, and comments; mismatches are logged at ERROR and terminate startup abnormally. Expression text and extra database objects are not compared. |
| `update` | Adds missing tables, columns, CHECK constraints, indexes, and comments only; extra objects remain untouched, and unfixable drift is logged as a warning. Missing `NOT NULL` columns are added nullable with a warning. |
| `create` | Drops registered tables in reverse order with `CASCADE`, then recreates them in registration order. |
| `create-drop` | Behaves like `create`, then drops registered tables on `Close` or SIGINT/SIGTERM. |

`create` and `create-drop` delete existing data. Reserve both modes for development and tests, never production.

### Transactions & Read Batches

Each non-read repository operation runs inside a transaction. `orm.WithTransaction` delegates to `orm.Transactor.InTx`, which supplies a transaction-scoped context; pass that context to repository methods to group related work. Repository writes also call the executor's `InTx`, so the executor implementation defines how nested calls are handled.

`orm.NewRepository` uses the configured read-batch limit. `FindAllInBatches` and `RunQueryInBatches` stream record slices up to the estimated memory limit; a record larger than the limit is delivered alone, and a handler error stops the query. `orm.NewRepositoryWithReadBatchSize` accepts an explicit positive byte count.

### Provider Contracts

Consumers supply the `orm.Dialect`, `orm.Executor`, and `orm.Provider` contracts. The dialect adapts SQL generation and type/identity handling, the executor performs queries and writes and provides transaction handling, and the provider combines execution, dialect, and schema inspection for DDL. The library ships no concrete dialect, executor, or provider; consumers can adapt their database driver or implement these interfaces.

### Sentinel Errors

The package exports errors for common invalid inputs and runtime conditions, including `orm.ErrNotFound`, `orm.ErrCheckFailed`, `orm.ErrUnknownFunction`, `orm.ErrNilProvider`, and `orm.ErrInvalidReadBatchSize`. Additional sentinels cover invalid model tags and table metadata, nil repository dependencies, schema mismatches, and invalid DDL modes.

For complete API details and examples, see the [`pkg/orm` package README](pkg/orm/README.md).

---

## Firestore Testcontainers (`pkg/testcontainers/firestore`)

The `pkg/testcontainers/firestore` package provides lightweight, isolated Google Cloud Firestore emulator container management for integration testing using [Testcontainers for Go](https://golang.testcontainers.org/) and the official Google Cloud module (`github.com/testcontainers/testcontainers-go/modules/gcloud/firestore`). It spins up ephemeral Firestore instances with zero host dependencies, exposing dynamic connection endpoints and project metadata.

### Container Lifecycle & Startup

Start an ephemeral Firestore container using `firestore.Run(ctx, opts...)`. The function provisions an emulator container, assigns dynamic host port mappings, waits until Firestore is ready to accept connections, and returns a `*firestore.Container` handle:

```go
package integration_test

import (
	"context"
	"testing"

	tcfirestore "github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/firestore"
)

func TestFirestoreContainerStartup(t *testing.T) {
	ctx := context.Background()

	// Spin up disposable Firestore emulator container
	container, err := tcfirestore.Run(ctx)
	if err != nil {
		t.Fatalf("Failed to start Firestore container: %v", err)
	}
	defer func() {
		if err := container.Terminate(ctx); err != nil {
			t.Fatalf("Failed to terminate container: %v", err)
		}
	}()

	// Introspect connection endpoints
	uri, err := container.URI(ctx)
	if err != nil {
		t.Fatalf("Failed to get container URI: %v", err)
	}
	t.Logf("Firestore container running at: %s (Project: %s)", uri, container.ProjectID())
}
```

### Functional Options & Customization

`firestore.Run(ctx, opts...)` accepts functional options (`Option`) to customize container image, project ID, datastore mode, environment variables, and raw Testcontainers options:

| Option | Signature | Description | Default |
|---|---|---|---|
| `WithImage` | `WithImage(image string) Option` | Specifies the Docker image tag for the Firestore emulator | `firestore.DefaultImage` (`"gcr.io/google.com/cloudsdktool/google-cloud-cli:emulators"`) |
| `WithProjectID` | `WithProjectID(projectID string) Option` | Sets the Google Cloud project ID for the emulator instance | `firestore.DefaultProjectID` (`"test-project"`) |
| `WithDatastoreMode` | `WithDatastoreMode(enabled ...bool) Option` | Runs the emulator in Datastore compatibility mode | `false` |
| `WithEnv` | `WithEnv(key, value string) Option` | Sets custom environment variables inside the container | `nil` |
| `WithContainerOptions` | `WithContainerOptions(opts ...testcontainers.ContainerCustomizer) Option` | Appends raw `testcontainers-go` container customizers | `nil` |

Helper functions `firestore.DefaultOptions()` and `firestore.NewOptions(opts...)` are also exported for programmatic options inspection.

### Connection Getters & Container Methods

The `*firestore.Container` instance provides helpers to retrieve dynamic connection details or manage container lifecycle:

| Method | Return Type | Description |
|---|---|---|
| `container.URI(ctx)` | `(string, error)` | Returns the connection URI (`host:port`) for the running Firestore container |
| `container.Host(ctx)` | `(string, error)` | Returns the host IP or hostname where the emulator is accessible |
| `container.Port(ctx)` | `(int, error)` | Returns the mapped external TCP port as an `int` |
| `container.ProjectID()` | `string` | Returns the configured Google Cloud Project ID |
| `container.DatastoreMode()` | `bool` | Returns whether the emulator is running in Datastore compatibility mode |
| `container.RawContainer()` | `*tcfirestore.Container` | Returns the underlying raw Testcontainers Firestore container handle |
| `container.Terminate(ctx)` | `error` | Stops and deletes the running container |

### Constants & Sentinel Errors

The package exports standard defaults and sentinel errors:

- `firestore.DefaultImage`: Default container image (`"gcr.io/google.com/cloudsdktool/google-cloud-cli:emulators"`).
- `firestore.DefaultPort`: Default internal TCP port (`"8080/tcp"`).
- `firestore.DefaultProjectID`: Default Google Cloud project ID (`"test-project"`).
- `firestore.ErrNilContainer`: Returned when attempting operations on a nil container instance (`"firestore container is nil"`).
- `firestore.ErrContainerNotRunning`: Returned when attempting operations on an unstarted or terminated container (`"firestore container is not running"`).

---

## Azurite Testcontainers (`pkg/testcontainers/azurite`)

The `pkg/testcontainers/azurite` package provides a reusable wrapper for the Azure Storage emulator, exposing mapped Blob, Queue, and Table service endpoints. Azurite implements Azure Storage APIs, not S3, so AWS S3 clients cannot connect directly to Azurite or Azure Blob. The helper does not change `pkg/storage` or the LocalStack-backed S3 integration tests.

### S3 Gateway Integration

The tagged integration tests exercise `pkg/storage` and the AWS S3 client through a separate S3Proxy gateway:

```text
AWS S3 SDK / pkg/storage -> S3Proxy -> Azurite Blob
```

The fixture uses `mcr.microsoft.com/azure-storage/azurite:3.37.0` and `andrewgaul/s3proxy:3.2.0` on a private Testcontainers network. S3Proxy's Azure backend uses `http://azurite-blob:10000/devstoreaccount1`, the Azurite emulator account name and key exposed by `DefaultAccountName` and `DefaultAccountKey`, and its `azureblob-sdk` provider. The test S3 endpoint is the gateway's dynamically mapped host port; requests use path-style addressing, region `us-east-1`, and AWS SigV4 credentials `azurite-test-access-key` / `azurite-test-secret-key`.

These credentials and endpoints are local test values only. The tests do not use live Azure or AWS credentials and do not imply that S3 speaks directly to Azure Blob or Azurite. See [the Azurite helper guide](pkg/testcontainers/azurite/README.md) for the fixture details and test command.

---

## MongoDB Testcontainers (`pkg/testcontainers/mongodb`)

The `pkg/testcontainers/mongodb` package provides lightweight, isolated MongoDB container management for integration testing using [Testcontainers for Go](https://golang.testcontainers.org/). It spins up ephemeral MongoDB instances with zero host dependencies, automatically exposes connection details, and provides ready-to-use managed client instances.

### Container Lifecycle & Startup

Start an ephemeral MongoDB container using `mongodb.Run(ctx, opts...)`. The function provisions a container, assigns dynamic host port mappings, waits until MongoDB is ready to accept connections, and returns a `*mongodb.Container` handle:

```go
package repository_test

import (
	"context"
	"testing"

	tcmongo "github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/mongodb"
)

func TestContainerStartup(t *testing.T) {
	ctx := context.Background()

	// Spin up disposable MongoDB container
	container, err := tcmongo.Run(ctx)
	if err != nil {
		t.Fatalf("Failed to start MongoDB container: %v", err)
	}
	defer func() {
		// Clean up and terminate container at test completion
		if err := container.Terminate(ctx); err != nil {
			t.Fatalf("Failed to terminate container: %v", err)
		}
	}()

	// Introspect connection endpoints
	connStr, err := container.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("Failed to get connection string: %v", err)
	}
	t.Logf("MongoDB container running at: %s", connStr)
}
```

### Functional Options & Customization

`mongodb.Run(ctx, opts...)` accepts functional options (`Option`) to customize container image, credentials, database initialization, replica sets, and environment variables:

| Option | Signature | Description | Default |
|---|---|---|---|
| `WithImage` | `WithImage(image string) Option` | Specifies the Docker image tag for the MongoDB container | `mongodb.DefaultImage` (`"mongo:6"`) |
| `WithUsername` | `WithUsername(username string) Option` | Sets root username for container authentication | `""` (no authentication) |
| `WithPassword` | `WithPassword(password string) Option` | Sets root password for container authentication | `""` (no authentication) |
| `WithDatabase` | `WithDatabase(database string) Option` | Configures default database created on startup (`MONGO_INITDB_DATABASE`) | `""` |
| `WithReplicaSet` | `WithReplicaSet(replicaSet string) Option` | Initializes a single-node replica set, required for transaction testing | `""` (standalone) |
| `WithEnv` | `WithEnv(key, value string) Option` | Sets custom environment variables inside the container | `nil` |
| `WithContainerOptions` | `WithContainerOptions(opts ...testcontainers.ContainerCustomizer) Option` | Appends raw `testcontainers-go` container customizers | `nil` |

Helper functions `mongodb.DefaultOptions()` and `mongodb.NewOptions(opts...)` are also exported for programmatic options inspection.

### Connection Getters & Managed Client

The `*mongodb.Container` instance provides helpers to retrieve dynamic connection details or immediately connect a managed `*pkg/mongodb.Client`:

| Method | Return Type | Description |
|---|---|---|
| `container.Client(ctx, opts...)` | `(*mongodb.Client, error)` | Returns a connected, ping-verified managed client prewired to container host, port, database, and auth |
| `container.ConnectionString(ctx)` | `(string, error)` | Returns the full connection URI (e.g., `mongodb://localhost:32768`) |
| `container.Host(ctx)` | `(string, error)` | Returns the host IP or hostname where the container is accessible |
| `container.Port(ctx)` | `(int, error)` | Returns the mapped external TCP port as an `int` |
| `container.Config(ctx)` | `(*config.Config, error)` | Returns a populated `Config` struct initialized with container connection details |
| `container.Database()` | `string` | Returns the configured default database name |
| `container.Username()` | `string` | Returns the configured root username |
| `container.Password()` | `string` | Returns the configured root password |
| `container.ReplicaSet()` | `string` | Returns the configured replica set name |
| `container.RawContainer()` | `*tcmongodb.MongoDBContainer` | Returns the underlying raw Testcontainers MongoDBContainer handle |
| `container.Terminate(ctx)` | `error` | Stops and deletes the running container |

### Integration Testing Patterns

#### 1. Repository Integration Test with Managed Client

Connect a managed client directly to an ephemeral container to test database operations against a real MongoDB engine:

```go
package repository_test

import (
	"context"
	"testing"
	"time"

	tcmongo "github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/mongodb"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Product struct {
	ID    string  `bson:"_id,omitempty"`
	SKU   string  `bson:"sku"`
	Price float64 `bson:"price"`
}

func TestProductRepository_Integration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// 1. Start MongoDB testcontainer with custom database
	container, err := tcmongo.Run(ctx,
		tcmongo.WithImage("mongo:7"),
		tcmongo.WithDatabase("test_store"),
	)
	if err != nil {
		t.Fatalf("Failed to start MongoDB container: %v", err)
	}
	defer func() {
		if err := container.Terminate(ctx); err != nil {
			t.Errorf("Failed to terminate container: %v", err)
		}
	}()

	// 2. Obtain preconfigured managed client
	client, err := container.Client(ctx)
	if err != nil {
		t.Fatalf("Failed to connect client: %v", err)
	}
	defer client.Disconnect(ctx)

	// 3. Execute database operations against default database
	coll := client.Collection("products")

	item := Product{SKU: "PROD-100", Price: 29.99}
	insertRes, err := coll.InsertOne(ctx, item)
	if err != nil {
		t.Fatalf("Failed to insert product: %v", err)
	}

	var found Product
	err = coll.FindOne(ctx, bson.M{"sku": "PROD-100"}).Decode(&found)
	if err != nil {
		t.Fatalf("Failed to query product: %v", err)
	}

	if found.Price != 29.99 {
		t.Errorf("Expected price 29.99, got %f", found.Price)
	}
	_ = insertRes
}
```

#### 2. Authenticated Container Setup

Configure username and password credentials for testing authenticated access and permission boundaries:

```go
func TestAuthenticatedMongoDB(t *testing.T) {
	ctx := context.Background()

	container, err := tcmongo.Run(ctx,
		tcmongo.WithImage("mongo:6"),
		tcmongo.WithUsername("admin"),
		tcmongo.WithPassword("supersecret"),
		tcmongo.WithDatabase("secure_db"),
	)
	if err != nil {
		t.Fatalf("Failed to start authenticated container: %v", err)
	}
	defer container.Terminate(ctx)

	// Client automatically connects using admin authSource and credentials
	client, err := container.Client(ctx)
	if err != nil {
		t.Fatalf("Failed to connect with credentials: %v", err)
	}
	defer client.Disconnect(ctx)

	// Verify health check succeeds under authenticated session
	if err := client.Ping(ctx); err != nil {
		t.Fatalf("Ping failed: %v", err)
	}
}
```

#### 3. Multi-Document Transactions with Replica Sets

MongoDB multi-document ACID transactions require a replica set topology. Use `WithReplicaSet` to spin up a single-node replica set for transaction testing:

```go
func TestMultiDocumentTransaction(t *testing.T) {
	ctx := context.Background()

	container, err := tcmongo.Run(ctx,
		tcmongo.WithReplicaSet("rs0"),
		tcmongo.WithDatabase("bank_db"),
	)
	if err != nil {
		t.Fatalf("Failed to start replica set container: %v", err)
	}
	defer container.Terminate(ctx)

	client, err := container.Client(ctx)
	if err != nil {
		t.Fatalf("Failed to connect client: %v", err)
	}
	defer client.Disconnect(ctx)

	// Access raw mongo driver client to initiate session & transaction
	rawClient := client.RawClient()
	session, err := rawClient.StartSession()
	if err != nil {
		t.Fatalf("Failed to start session: %v", err)
	}
	defer session.EndSession(ctx)

	accounts := client.Collection("accounts")

	// Execute transactional multi-document balance transfer
	_, err = session.WithTransaction(ctx, func(sessCtx context.Context) (interface{}, error) {
		if _, err := accounts.InsertOne(sessCtx, bson.M{"account": "A", "balance": 100}); err != nil {
			return nil, err
		}
		if _, err := accounts.InsertOne(sessCtx, bson.M{"account": "B", "balance": 50}); err != nil {
			return nil, err
		}
		return nil, nil
	})
	if err != nil {
		t.Fatalf("Transaction failed: %v", err)
	}
}
```

### Constants & Sentinel Errors

`pkg/testcontainers/mongodb` exports the following default constants and error sentinels:

- `mongodb.DefaultImage`: `"mongo:6"`
- `mongodb.DefaultPort`: `"27017/tcp"`
- `mongodb.ErrNilContainer`: Returned when calling methods on a nil container instance (`"mongodb container is nil"`).
- `mongodb.ErrContainerNotRunning`: Returned when calling methods on a container whose underlying Docker process is not running (`"mongodb container is not running"`).

---

## MongoDB Testing Toolkit (`pkg/testing/mongodb`)

The `pkg/testing/mongodb` package provides a dedicated, highly ergonomic MongoDB client and fixture management toolkit tailored specifically for automated test suites, integration tests, and test fixture isolation.

### Architectural Separation & Test State Isolation

In production (`pkg/mongodb`), configuration is intentionally strict: it is loaded exclusively from `OHM9996_MONGODB_*` environment variables, and any fatal connection failure initiates peaceful process termination (`os.Exit(0)`). In contrast, automated testing workflows require maximum flexibility, zero environment side-effects, explicit error propagation without process termination, and deterministic test state isolation:

| Feature / Behavior | Production (`pkg/mongodb`) | Container Lifecycle (`pkg/testcontainers/mongodb`) | Test Harness (`pkg/testing/mongodb`) |
|---|---|---|---|
| **Primary Scope** | Application runtime | Ephemeral Docker container | Test client & fixture lifecycle |
| **Configuration** | `OHM9996_MONGODB_*` env vars | Functional container options | Connection strings (URI) or functional options |
| **Failure Handling** | Peaceful exit (`os.Exit(0)`) | Returns Go `error` | Returns Go `error` / `tb.Fatalf` |
| **Lifecycle Hooks** | Manual `client.Disconnect` | Manual `container.Terminate` | Automated `tb.Cleanup` registration |
| **Fixture Helpers** | None (read/write only) | None (container only) | `TruncateCollections`, `DropDatabase`, etc. |

### URI Connection & Functional Options

Connect to any MongoDB instance programmatically using either direct connection strings or granular functional options:

```go
package repository_test

import (
	"context"
	"testing"
	"time"

	testmongo "github.com/nawaphonOHM/whatever/v3/pkg/testing/mongodb"
)

func TestClientConnectionModes(t *testing.T) {
	ctx := context.Background()

	// Mode 1: Connect via URI string (e.g. from Testcontainers or external test DB)
	clientURI, err := testmongo.ConnectURI(ctx, "mongodb://localhost:27017/test_db")
	if err != nil {
		t.Fatalf("URI connection failed: %v", err)
	}
	defer clientURI.Close(ctx)

	// Mode 2: Connect via programmatic functional options without environment variables
	clientOpts, err := testmongo.Connect(ctx,
		testmongo.WithHost("127.0.0.1"),
		testmongo.WithPort(27017),
		testmongo.WithDatabase("test_db"),
		testmongo.WithUsername("testuser"),
		testmongo.WithPassword("secret"),
		testmongo.WithConnectTimeout(5*time.Second),
		testmongo.WithPoolLimits(5, 50),
	)
	if err != nil {
		t.Fatalf("Options connection failed: %v", err)
	}
	defer clientOpts.Close(ctx)
}
```

### Automated testing.TB Lifecycle Integration

`NewTestClient` and `NewTestClientURI` accept `testing.TB` (`*testing.T` or `*testing.B`), verify connectivity, fail immediately on connection errors via `tb.Fatalf`, and automatically register graceful client disconnection with `tb.Cleanup`:

```go
package repository_test

import (
	"context"
	"testing"

	tcmongo "github.com/nawaphonOHM/whatever/v3/pkg/testcontainers/mongodb"
	testmongo "github.com/nawaphonOHM/whatever/v3/pkg/testing/mongodb"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Account struct {
	ID    string  `bson:"_id,omitempty"`
	Owner string  `bson:"owner"`
	Total float64 `bson:"total"`
}

func TestAccountRepository(t *testing.T) {
	ctx := context.Background()

	// 1. Spin up ephemeral container
	container, err := tcmongo.Run(ctx, tcmongo.WithDatabase("banking"))
	if err != nil {
		t.Fatalf("Failed to start container: %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(ctx) })

	connURI, err := container.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("Failed to obtain connection URI: %v", err)
	}

	// 2. Initialize test client — automatically handles connection failure assertions and cleanup teardown
	client := testmongo.NewTestClientURI(t, connURI, testmongo.WithDatabase("banking"))

	// 3. Clear collections before running assertions
	if err := client.TruncateCollections(ctx); err != nil {
		t.Fatalf("Failed to truncate collections: %v", err)
	}

	// 4. Execute repository queries
	accounts := client.Collection("accounts")
	_, err = accounts.InsertOne(ctx, Account{Owner: "Alice", Total: 250.00})
	if err != nil {
		t.Fatalf("Failed to insert account: %v", err)
	}

	var found Account
	err = accounts.FindOne(ctx, bson.M{"owner": "Alice"}).Decode(&found)
	if err != nil {
		t.Fatalf("Failed to find account: %v", err)
	}
	if found.Total != 250.00 {
		t.Errorf("Expected total 250.00, got %f", found.Total)
	}
}
```

### Database & Collection Fixtures

`*testmongo.TestClient` provides dedicated state-isolation helpers:

- **`TruncateCollections(ctx, collections...)`**: Deletes all documents from specific collections, or truncates all non-system collections when called with no arguments.
- **`DropDatabase(ctx, name...)`**: Drops the specified database or the configured default database.
- **`DropCollection(ctx, collection, dbName...)`**: Drops a specific collection from the target database.
- **`ListCollectionNames(ctx, dbName...)`**: Returns all non-system collection names in the specified database.

```go
func TestFixtureIsolation(t *testing.T) {
	ctx := context.Background()
	client := testmongo.NewTestClientURI(t, "mongodb://localhost:27017/test_fixtures")

	// Reset state between tests
	_ = client.TruncateCollections(ctx, "users", "sessions") // Truncate specified collections
	_ = client.TruncateCollections(ctx)                      // Truncate all non-system collections
	_ = client.DropCollection(ctx, "temp_cache")             // Drop a single collection
	_ = client.DropDatabase(ctx)                             // Drop default database
}
```

### Parallel Subtest Isolation

Execute parallel subtests safely by allocating unique databases per subtest:

```go
func TestParallelSubtests(t *testing.T) {
	connURI := "mongodb://localhost:27017"

	scenarios := []struct {
		name string
		db   string
	}{
		{name: "Subtest_1", db: "test_db_1"},
		{name: "Subtest_2", db: "test_db_2"},
	}

	for _, s := range scenarios {
		s := s
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()

			client := testmongo.NewTestClientURI(t, connURI, testmongo.WithDatabase(s.db))
			defer func() { _ = client.DropDatabase(ctx, s.db) }()

			coll := client.Collection("data")
			_, err := coll.InsertOne(ctx, bson.M{"scenario": s.name})
			if err != nil {
				t.Fatalf("Insert failed: %v", err)
			}
		})
	}
}
```

### Constants & Sentinel Errors

`pkg/testing/mongodb` exports the following default constants and sentinel errors:

- `mongodb.DefaultHost`: `"localhost"`
- `mongodb.DefaultPort`: `27017`
- `mongodb.DefaultProtocol`: `"mongodb"`
- `mongodb.DefaultConnectTimeout`: `10s`
- `mongodb.DefaultServerSelectionTimeout`: `5s`
- `mongodb.DefaultSocketTimeout`: `10s`
- `mongodb.DefaultMaxConnIdleTime`: `10m`
- `mongodb.DefaultMaxPoolSize`: `100`
- `mongodb.DefaultMinPoolSize`: `5`
- `mongodb.DefaultUUIDRepresentation`: `"unspecified"`
- `mongodb.ErrNilClient`: `"mongodb test client is nil"`
- `mongodb.ErrNilConfig`: `"mongodb config cannot be nil"`
- `mongodb.ErrEmptyURI`: `"mongodb uri cannot be empty"`
- `mongodb.ErrInvalidPort`: `"mongodb port must be between 1 and 65535"`
- `mongodb.ErrNilTestingTB`: `"testing.TB cannot be nil"`
- `mongodb.ErrNoDocuments`: `"mongo: no documents in result"`

---

## Configuration

All environment variables read by the library use the **`OHM9996_`** prefix.

Configuration values are resolved using the following order of precedence:
1. **System Environment Variables**: Explicit environment variables set on the host or container environment take top priority.
2. **Environment File**: Unless explicit filenames are supplied to a config loader, it reads the first existing file from `.env` and `configs/.env`; missing files are ignored. Existing system environment values are not overwritten.
3. **Library Defaults**: If a variable is unset across environment sources, built-in defaults defined on the configuration structs are applied.

### Server General Settings

| Variable | Type | Default | Description |
|---|---|---|---|
| `OHM9996_SERVER_HOST` | `string` | `""` (all interfaces) | Network interface address to bind HTTP listener |
| `OHM9996_SERVER_PORT` | `int` | `8080` | TCP port number for incoming HTTP requests |
| `OHM9996_GIN_MODE` | `string` | `release` | Gin engine mode (`debug`, `release`, `test`) |
| `OHM9996_APP_VERSION` | `string` | `""` | Application version reported in `/health` and `/ready` response metadata |
| `OHM9996_SERVER_DISPLAY_NAME` | `string` | `application` | Service display name used for startup banners and logging |
| `OHM9996_SERVER_ENABLE_ACCESS_LOG` | `bool` | `true` | Enables HTTP request access logging middleware |
| `OHM9996_SERVER_ENABLE_METRICS` | `bool` | `false` | Enables Prometheus `/metrics` scraping endpoint |
| `OHM9996_SERVER_ENABLE_PROFILING` | `bool` | `false` | Enables runtime pprof profiling endpoints |
| `OHM9996_SERVER_PROFILE_PATH` | `string` | `/debug/pprof` | Base URL path prefix for runtime pprof profiling endpoints |

### Server Timeouts

| Variable | Type | Default | Description |
|---|---|---|---|
| `OHM9996_SERVER_READ_TIMEOUT` | `duration` | `10s` | Maximum duration for reading the entire request (including body) |
| `OHM9996_SERVER_WRITE_TIMEOUT` | `duration` | `10s` | Maximum duration before timing out writes of the response |
| `OHM9996_SERVER_IDLE_TIMEOUT` | `duration` | `60s` | Maximum duration to wait for the next request on keep-alive connections |
| `OHM9996_SERVER_SHUTDOWN_TIMEOUT` | `duration` | `10s` | Graceful shutdown deadline before forcefully terminating active connections |

### Server Resource Limits

| Variable | Type | Default | Description |
|---|---|---|---|
| `OHM9996_SERVER_READ_HEADER_TIMEOUT` | `duration` | `5s` | Maximum duration allowed to read HTTP request headers |
| `OHM9996_SERVER_MAX_HEADER_BYTES` | `int` | `1048576` (1MB) | Maximum allowed HTTP request header size in bytes |
| `OHM9996_SERVER_MAX_BODY_SIZE` | `int64` | `33554432` (32MB) | Maximum allowed multipart memory and request body payload in bytes |

### HTTP Path & Routing Handling

| Variable | Type | Default | Description |
|---|---|---|---|
| `OHM9996_SERVER_REDIRECT_TRAILING_SLASH` | `bool` | `true` | Automatically redirects requests with or without trailing slashes |
| `OHM9996_SERVER_REDIRECT_FIXED_PATH` | `bool` | `false` | Automatically corrects URL casing and cleans redundant segments |
| `OHM9996_SERVER_HANDLE_METHOD_NOT_ALLOWED` | `bool` | `true` | Returns RFC 9457 405 Method Not Allowed when route exists for other methods |
| `OHM9996_SERVER_USE_RAW_PATH` | `bool` | `false` | Uses raw `req.URL.RawPath` instead of unescaped `req.URL.Path` for route matching |
| `OHM9996_SERVER_UNESCAPE_PATH_VALUES` | `bool` | `true` | Unescapes URI path parameters before passing to endpoint handlers |
| `OHM9996_SERVER_REMOVE_EXTRA_SLASH` | `bool` | `false` | Removes redundant consecutive slashes from URL path prior to matching |

### Upstream Proxy & Forwarded Headers

| Variable | Type | Default | Description |
|---|---|---|---|
| `OHM9996_SERVER_TRUSTED_PROXIES` | `[]string` | `""` (none) | Comma-separated list of trusted upstream proxy IP addresses or CIDR blocks |
| `OHM9996_SERVER_REMOTE_IP_HEADERS` | `[]string` | `X-Forwarded-For, X-Real-IP` | Comma-separated list of proxy headers inspected to determine real client IP |
| `OHM9996_SERVER_FORWARDED_BY_CLIENT_IP` | `bool` | `true` | Resolves client IP using closest proxy in header chain when trusted |

### CORS Policy Configuration

CORS policies are supplied as literal YAML or JSON documents through environment variables. JSON takes precedence if both are set; absent policies disable CORS, while invalid policies log a warning and allow server startup to continue with CORS disabled.

| Variable | Type | Default | Description |
|---|---|---|---|
| `OHM9996_SERVER_CORS_YML_YAML` | `string` | `""` (absent) | Literal YAML document containing the CORS policy |
| `OHM9996_SERVER_CORS_JSON` | `string` | `""` (absent) | Literal JSON document containing the CORS policy; takes precedence over YAML |
| `OHM9996_SERVER_CORS_PATH` | `string` | ignored | Deprecated legacy path; no longer configures CORS |

### OpenTelemetry Tracing Configuration

| Variable | Type | Default | Description |
|---|---|---|---|
| `OHM9996_OTEL_ENABLED` | `bool` | `true` | Enables OpenTelemetry distributed tracing and span instrumentation |
| `OHM9996_OTEL_SERVICE_NAME` | `string` | `whatever-service` | Service name reported to OpenTelemetry collectors |
| `OHM9996_OTEL_EXPORTER_OTLP_ENDPOINT` | `string` | `localhost:4317` | Collector host:port address or URL endpoint |
| `OHM9996_OTEL_EXPORTER_OTLP_PROTOCOL` | `string` | `grpc` | Transport protocol (`grpc`, `http`, `http/protobuf`, `http/json`) |
| `OHM9996_OTEL_INSECURE` | `bool` | `true` | Configures insecure transport for OTLP exporter connections; set to `false` when the collector requires a secure transport |
| `OHM9996_OTEL_SAMPLE_RATE` | `float64` | `1.0` | Trace sampling ratio between `0.0` (0%) and `1.0` (100%) |
| `OHM9996_OTEL_SKIP_PATHS` | `string` | `""` | Comma-separated list of URL paths excluded from tracing spans |

### MongoDB Configuration

| Variable | Type | Default | Description |
|---|---|---|---|
| `OHM9996_MONGODB_HOST` | `string` | `""` (Required) | Hostname or IP address of the MongoDB server |
| `OHM9996_MONGODB_PORT` | `int` | `27017` | Network port (1–65535, optional when using `mongodb+srv`) |
| `OHM9996_MONGODB_PROTOCOL` | `string` | `mongodb` | Connection protocol (`mongodb` or `mongodb+srv`) |
| `OHM9996_MONGODB_DATABASE` | `string` | `""` (empty) | Default application database for direct collection access |
| `OHM9996_MONGODB_USERNAME` | `string` | `""` (empty) | Username for authentication (optional, paired with password) |
| `OHM9996_MONGODB_PASSWORD` | `string` | `""` (empty) | Password for authentication (optional, paired with username) |
| `OHM9996_MONGODB_AUTH_SOURCE` | `string` | `""` (empty) | Authentication database name (e.g., `admin`) |
| `OHM9996_MONGODB_APP_NAME` | `string` | `""` (empty) | Application name for connection metadata and diagnostics |
| `OHM9996_MONGODB_UUID_REPRESENTATION` | `string` | `unspecified` | UUID binary representation (`unspecified`, `standard`, `csharpLegacy`, `javaLegacy`, `pythonLegacy`) |
| `OHM9996_MONGODB_CONNECT_TIMEOUT` | `duration` | `10s` | Maximum duration for initial TCP connection establishment |
| `OHM9996_MONGODB_SERVER_SELECTION_TIMEOUT` | `duration` | `5s` | Timeout for cluster server discovery and primary election |
| `OHM9996_MONGODB_SOCKET_TIMEOUT` | `duration` | `10s` | Socket read and write operation timeout |
| `OHM9996_MONGODB_MAX_CONN_IDLE_TIME` | `duration` | `10m` | Maximum idle duration before an unused connection is closed |
| `OHM9996_MONGODB_MAX_POOL_SIZE` | `uint64` | `100` | Maximum number of concurrent connections in the pool |
| `OHM9996_MONGODB_MIN_POOL_SIZE` | `uint64` | `5` | Minimum number of idle connections maintained in the pool |

If required configuration (`OHM9996_MONGODB_HOST`) is missing, `mongodb.Connect()` logs a diagnostic and triggers graceful exit handling (`os.Exit(0)` by default). Connection, ping, or probe failures trigger abnormal exit handling (`os.Exit(1)` by default). If the exit hook is replaced with one that returns, the error is returned to the caller.

### ORM Configuration

| Variable | Type | Default | Description |
|---|---|---|---|
| `OHM9996_ORM_DDL_MODE` | `string` | `none` | DDL mode: `none`, `validate`, `update`, `create`, or `create-drop` (trimmed and case-insensitive). `create` and `create-drop` delete existing data; use only for development and tests. |
| `OHM9996_ORM_READ_BATCH_SIZE` | `string` | `20MB` (20 MiB) | Positive integer byte size; the unit suffix is optional. `B`, `KB`/`KiB`, `MB`/`MiB`, and `GB`/`GiB` are supported, case-insensitively, with `KB`/`KiB`, `MB`/`MiB`, and `GB`/`GiB` interpreted as powers of 1024. |

### Object Storage Configuration

| Variable | Type | Default | Description |
|---|---|---|---|
| `OHM9996_STORAGE_BUCKET` | `string` | `""` (Required) | Default bucket name (3 to 222 characters) |
| `OHM9996_STORAGE_REGION` | `string` | `"us-east-1"` | AWS region or S3-compatible region identifier |
| `OHM9996_STORAGE_ACCESS_KEY_ID` | `string` | `""` (empty) | Access key ID for static authentication |
| `OHM9996_STORAGE_SECRET_ACCESS_KEY` | `string` | `""` (empty) | Secret access key for static authentication |
| `OHM9996_STORAGE_SESSION_TOKEN` | `string` | `""` (empty) | AWS session token for temporary credentials |
| `OHM9996_STORAGE_ENDPOINT` | `string` | `""` (empty) | Custom service endpoint URL or hostname (takes precedence over `BUCKET_URL`) |
| `OHM9996_STORAGE_BUCKET_URL` | `string` | `""` (empty) | Custom bucket URL (used if `ENDPOINT` is unset) |
| `OHM9996_STORAGE_PORT` | `int` | `0` | Custom port number (1–65535), applied only when endpoint/bucket URL lacks explicit port |
| `OHM9996_STORAGE_USE_PATH_STYLE` | `bool` | `false` | Force path-style addressing (`true`/`false`) |
| `OHM9996_STORAGE_INSECURE` | `bool` | `false` | Force endpoint/bucket URL scheme to `http` (`true`/`false`) |
| `OHM9996_STORAGE_DISABLE_SSL` | `bool` | `false` | Force endpoint/bucket URL scheme to `http` (`true`/`false`) |
| `OHM9996_STORAGE_CONNECT_TIMEOUT` | `duration` | `10s` | Maximum duration bounding TCP dial and TLS handshake on transport client (ignored if `WithHTTPClient` is provided) |
| `OHM9996_STORAGE_REQUEST_TIMEOUT` | `duration` | `30s` | Per-request timeout bounding header arrival for `GetObject` and whole transfer duration for `PutObject` |
| `OHM9996_STORAGE_PING_TIMEOUT` | `duration` | `5s` | Maximum duration for bucket connectivity probes |
| `OHM9996_STORAGE_PRESIGN_EXPIRY` | `duration` | `15m` | Default pre-signed URL expiration duration (maximum 7 days; used when `ExpiresIn` is `0`) |

When loading configuration via `storage.Connect()` or `config.LoadConfig()`, if mandatory configuration (`OHM9996_STORAGE_BUCKET`) is missing, the client logs diagnostic error details and triggers graceful termination (`exitFunc(0)`). Startup connectivity probe failures trigger abnormal termination (`exitFunc(1)`).

### Structured Logger Configuration

Structured logging via `pkg/logging` is configured entirely through `OHM9996_LOGGING_*` and `OHM9996_CLOUD_PROVIDER` environment variables with zero code changes required. In addition, framework-level HTTP access logging in the REST server is toggled via the `OHM9996_SERVER_ENABLE_ACCESS_LOG` environment variable.

| Environment Variable | Type | Default | Description |
|---|---|---|---|
| `OHM9996_LOGGING_OUTPUT` | `string` | `"stdout"` | Output destination (`stdout`, `stderr`, `discard`, or file path) |
| `OHM9996_LOGGING_LEVEL` | `string` | `"info"` | Minimum log level threshold (`trace`, `debug`, `info`, `warn`/`warning`, `error`, `fatal`/`critical`/`crit`/`panic`) |
| `OHM9996_LOGGING_FORMAT` | `string` | `"text"` | Log record serialization scheme (`text` or `json`). Ignored when GCP structured logging is active (always JSON) |
| `OHM9996_CLOUD_PROVIDER` | `string` | `""` (empty) | Cloud provider environment identifier. Set to `"gcp"` for Google Cloud Logging `LogEntry` JSON formatting when OpenTelemetry is disabled (ignores `OHM9996_LOGGING_FORMAT`) |
| `OHM9996_LOGGING_ADD_SOURCE` | `bool` | `false` | When true, includes caller file path and line number in record attributes (or `logging.googleapis.com/sourceLocation` in GCP mode) |
| `OHM9996_LOGGING_DISABLE_TRACE_CORRELATION` | `bool` | `false` | When true, disables automatic OpenTelemetry `trace_id` and `span_id` extraction (also enables GCP mode when `OHM9996_CLOUD_PROVIDER=gcp`) |
| `OHM9996_SERVER_ENABLE_ACCESS_LOG` | `bool` | `true` | Environment variable controlling Gin HTTP access logging middleware in REST server |

---

## Consumer Bootstrap

This complete example requires a reachable MongoDB deployment and `OHM9996_MONGODB_HOST` (plus credentials if authentication is enabled); `mongodb.Connect` performs a mandatory startup ping and probe. It uses the default CORS behavior, so no CORS environment variable is required. Set `OHM9996_SERVER_CORS_YML_YAML` or `OHM9996_SERVER_CORS_JSON` to a literal policy document when the application needs custom CORS behavior.

```go
package main

import (
	"context"
	"time"

	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

type Item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func main() {
	ctx := context.Background()

	// 1. Initialize MongoDB connection with zero-boilerplate environment configuration
	mongoClient, err := mongodb.Connect(ctx)
	if err != nil {
		logging.FatalContext(ctx, "Failed to initialize MongoDB", "error", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := mongoClient.Disconnect(shutdownCtx); err != nil {
			logging.ErrorContext(shutdownCtx, "MongoDB disconnect error", "error", err)
		}
	}()

	// 2. Define domain API registration
	itemsColl := mongoClient.Collection("items", "app_db")
	_ = itemsColl

	itemAPI := &rest.RRestAPIRegistration{
		Version: 1,       // Mounts under /api/v1 prefix
		Prefix:  "/items", // Route prefix: /api/v1/items
		Apis: []*rest.ExportableAPI{
			{
				Path:   "",
				Method: rest.GET,
				Handler: func(c rest.Context) rest.Response {
					items := []Item{
						{ID: "1", Name: "Widget"},
						{ID: "2", Name: "Gadget"},
					}
					return rest.OK(items, "Items retrieved successfully")
				},
			},
			{
				Path:   "/:id",
				Method: rest.GET,
				Handler: func(c rest.Context) rest.Response {
					id := c.Param("id")
					if id == "" {
						return rest.BadRequest("INVALID_ID", "Item ID is required")
					}
					return rest.OK(Item{ID: id, Name: "Widget"})
				},
			},
		},
	}

	// 3. Assemble the blueprint with default CORS behavior
	blueprint := rest.NewBluePrint().WithAPIs(itemAPI)

	// 4. Start HTTP server (blocks until SIGINT / SIGTERM signal, then gracefully drains)
	if err := rest.StartREST(blueprint); err != nil {
		logging.FatalContext(ctx, "Server encountered fatal error", "error", err)
	}
}
```

---

## Development Workflows

The project provides standard local development, testing, linting, formatting, and dependency verification targets for contributors and CI pipelines.

### Linux Development Container

For a consistent Linux environment, open this repository in a Dev Container-capable IDE (for example, VS Code with the Dev Containers extension) and choose **Reopen in Container**. The container provides Go `1.27.5`, Git, Make, Bash, `jq`, and `golangci-lint`.

Run the standard checks from the repository root:

```bash
make test
make lint
```

`make test-integration` is optional and requires a running Docker-compatible host runtime accessible through the forwarded Docker socket. The regular unit tests and lint checks do not require Docker.

### Makefile Targets

The repository includes a dedicated `Makefile` defining verification, test, and maintenance targets:

| Target | Command | Description |
|---|---|---|
| `make` / `make help` | `make help` | Displays list of available Makefile targets with descriptions |
| `make build` | `go build -v ./...` | Verifies compilation of all library packages |
| `make test` | `go test -race -v ./...` | Runs the standard, untagged test suite with the race detector; excludes tests requiring the `testcontainers` build tag |
| `make test-integration` | `go test -tags=testcontainers -race -v ./...` | Runs the suite with Docker-dependent Testcontainers tests enabled; requires a working Docker-compatible runtime |
| `make test-coverage` | `go test -race -coverprofile=coverage.out ./...` | Runs the standard, untagged test suite and generates an HTML code coverage report (`coverage.html`) |
| `make vet` | `go vet ./...` | Runs standard Go static analysis (`go vet`) across all packages |
| `make lint` | `bash ./ai-cheat-detector.sh`; `golangci-lint run --timeout=5m` (or `go vet ./...`) | Scans for and reports `//nolint:` directives first; the detector uses `jq` to format matches. |
| `make tidy` | `go mod tidy && go mod verify` | Tidies and verifies Go module dependencies in `go.mod` and `go.sum` |
| `make all` | `make test vet build` | Runs the full verification pipeline (`test`, `vet`, and `build`) |
| `make clean` | `rm -rf bin tmp coverage.out coverage.html profile.out` | Cleans temporary test coverage, profiling, and build artifact files |

### Testing & Code Coverage

#### Full Test Suite (Makefile)

Run the standard untagged test suite with Go's race detector enabled. Tests guarded by the `testcontainers` build tag are excluded:
```bash
make test
```

#### Docker-Dependent Testcontainers Integration Tests

The MongoDB, Firestore, Azurite, and LocalStack-backed `pkg/storage` integration tests are guarded by the `testcontainers` build tag and require Docker (or a compatible Docker runtime). The storage suite starts `localstack/localstack:4.14.0`, uses local dummy credentials, and does not contact AWS. These tests are not included in `make test`, `make test-coverage`, or `make all`.

Run all tagged tests through the Makefile target, or run an integration package directly:

```bash
# Run the full suite with Testcontainers integration tests enabled
make test-integration

# Run the LocalStack-backed storage integration tests
go test -tags=testcontainers -race -v ./pkg/storage

# Run only the MongoDB Testcontainers integration tests
go test -tags=testcontainers -race -v ./pkg/testcontainers/mongodb/...

# Run only the Firestore Testcontainers integration tests
go test -tags=testcontainers -race -v ./pkg/testcontainers/firestore/...

# Run the Azurite S3-to-Blob gateway integration tests
go test -tags=testcontainers -race -v ./pkg/testcontainers/azurite/...
```

#### Coverage Profiling & Visualization (Makefile)

Generate a code coverage profile and export an interactive HTML visualization:
```bash
# Generate coverage.out and coverage.html
make test-coverage

# View generated coverage report in browser (optional)
xdg-open coverage.html 2>/dev/null || open coverage.html 2>/dev/null || echo "Report generated: coverage.html"
```

#### Targeted & Direct Test Execution (Go Toolchain)

To execute specific packages or subsets of tests directly without running the entire suite (note: these are direct `go test` toolchain commands, not Makefile targets):

```bash
# Run unit tests only for public packages
go test -v ./pkg/...

# Run unit tests only for internal implementation packages
go test -v ./internal/...

# Run targeted package tests (e.g., REST routing, MongoDB client, or ORM)
go test -v ./pkg/rest/...
go test -v ./pkg/mongodb/...
go test -v ./pkg/testing/mongodb/...
go test -v ./pkg/orm/...

# Run MongoDB Testcontainers integration tests (requires Docker)
go test -tags=testcontainers -race -v ./pkg/testcontainers/mongodb/...

# Run Firestore Testcontainers integration tests (requires Docker)
go test -tags=testcontainers -race -v ./pkg/testcontainers/firestore/...

# Run Azurite S3-to-Blob gateway Testcontainers integration tests (requires Docker)
go test -tags=testcontainers -race -v ./pkg/testcontainers/azurite/...
```

### Static Analysis & Linting

#### Linting & Vetting (Makefile)

`make lint` first runs `bash ./ai-cheat-detector.sh`, which scans for and reports `//nolint:` directives and uses `jq` to format matches. This detector is currently report-only: finding a directive does not itself fail the script. If installed, `golangci-lint run --timeout=5m` runs next; otherwise the target falls back to `go vet ./...`.

Run the lint target or standard static analysis directly:
```bash
# Run the detector, then golangci-lint (or go vet if golangci-lint is unavailable)
make lint

# Run go vet explicitly across all packages
make vet
```

#### Linter Auto-Fixing (Direct Tooling)

To automatically fix supported linter issues (direct CLI command, not a Makefile target):
```bash
golangci-lint run --fix
```

### Code Formatting

Ensure all Go source files adhere to standard formatting conventions. The Makefile does not define a `format` target; format code directly using the Go toolchain:

```bash
# Format and simplify Go source files
gofmt -s -w .

# Or format all packages via standard go fmt
go fmt ./...
```

### Dependency Management & Verification

Maintain clean `go.mod` and `go.sum` files and verify cryptographic checksums of dependencies:

```bash
# Tidy unused requirements and verify module checksums via Makefile
make tidy

# Or run individual Go toolchain commands directly (non-Makefile)
go mod tidy
go mod verify
```

### Full Verification Pipeline

Run the standard verification pipeline locally before submitting changes or creating pull requests. `make all` does not include the Docker-dependent `make test-integration` target:
```bash
make all
```

---

## Continuous Integration

The repository includes a GitHub Actions workflow (`.github/workflows/ci.yml`) configured to:
- Enforce Go module integrity (`go mod verify` and dirty check on `go.mod`/`go.sum`).
- Run `ai-cheat-detector.sh` to scan for and report `//nolint:` directives, then execute static analysis with `golangci-lint` (`--timeout=5m --build-tags=testcontainers`).
- Run the standard untagged test suite across all packages with race detection and coverage collection (`go test -race -v -coverprofile=coverage.out ./...`).
- Run only the tagged MongoDB Testcontainers integration tests separately (`go test -tags=testcontainers -race -v ./pkg/testcontainers/mongodb/...`); CI does not run the tagged Firestore, LocalStack storage, or Azurite integration suites.
- Verify compilation of all library packages with `go build -v ./...`.
