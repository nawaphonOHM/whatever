# MongoDB

The `mongodb` package is the public entrypoint for connecting consuming services
to MongoDB. It follows the same modular library pattern as `pkg/rest`:
applications interact with clean public APIs, while configuration and implementation
details remain internal to this library.

## Configuration

The client loads and validates configuration from environment variables when it
is started. Configuration values are intentionally not exposed as public
structs or functional options, so importing applications use the standardized
`OHM9996_MONGODB_*` environment variables.

| Environment variable | Description | Required / Default |
| --- | --- | --- |
| `OHM9996_MONGODB_HOST` | Hostname or IP address of the MongoDB server | Required |
| `OHM9996_MONGODB_PORT` | Network port (1–65535, optional for `mongodb+srv`) | `27017` |
| `OHM9996_MONGODB_PROTOCOL` | Connection protocol (`mongodb` or `mongodb+srv`) | `mongodb` |
| `OHM9996_MONGODB_DATABASE` | Default application database for direct collection access | `""` (empty) |
| `OHM9996_MONGODB_USERNAME` | Username for authentication (optional, paired with password) | `""` (empty) |
| `OHM9996_MONGODB_PASSWORD` | Password for authentication (optional, paired with username) | `""` (empty) |
| `OHM9996_MONGODB_AUTH_SOURCE` | Authentication database name (e.g., `admin`) | `""` (empty) |
| `OHM9996_MONGODB_APP_NAME` | Application name for connection metadata and diagnostics | `""` (empty) |
| `OHM9996_MONGODB_UUID_REPRESENTATION` | UUID binary representation (`unspecified`, `standard`, `csharpLegacy`, `javaLegacy`, `pythonLegacy`) | `unspecified` |
| `OHM9996_MONGODB_CONNECT_TIMEOUT` | Maximum duration for initial TCP connection establishment | `10s` |
| `OHM9996_MONGODB_SERVER_SELECTION_TIMEOUT` | Timeout for cluster server discovery and primary election | `5s` |
| `OHM9996_MONGODB_SOCKET_TIMEOUT` | Socket read and write operation timeout | `10s` |
| `OHM9996_MONGODB_MAX_CONN_IDLE_TIME` | Maximum idle duration before an unused connection is closed | `10m` |
| `OHM9996_MONGODB_MAX_POOL_SIZE` | Maximum number of concurrent connections in the pool | `100` |
| `OHM9996_MONGODB_MIN_POOL_SIZE` | Minimum number of idle connections maintained in the pool | `5` |

If mandatory configuration (`HOST`) is missing, or if connection fails after TLS fallback, the client logs a descriptive error and triggers peaceful termination (`exitFunc(0)`).

The environment-backed configuration, defaults, validation, and driver option
construction live in `internal/mongodb/config` and `internal/mongodb/client`. They are not part of the API available
to importing projects.

## Connection Lifecycle & TLS Fallback

Calling `mongodb.Connect(ctx)` executes a two-phase connection flow:
1. **Unencrypted Connection Attempt**: First attempts to connect to the MongoDB
   server without TLS (`tls=false`), then performs a mandatory multi-step probe
   sequence to verify connectivity and permissions.
2. **Automatic TLS Fallback**: If the server rejects the unencrypted connection
   indicating TLS/SSL is required (e.g., MongoDB Atlas or secured clusters), the
   client automatically retries connection with TLS enabled (`tls=true`).
3. **Failure Handling**: If connectivity cannot be established after retry or
   any step in the mandatory probe sequence fails, the client routes the error through
   Central Log and returns the underlying error.

## Usage

Example usage:

```go
client, err := mongodb.Connect(ctx)
if err != nil {
	return err
}
defer client.Disconnect(ctx)

// Access collections using the default configured database:
users := client.Collection("users")

// Or explicitly specify a database override:
orders := client.Collection("orders", "custom_db")
```

### Startup Connectivity Verification

`mongodb.Connect(ctx)` executes a four-step connectivity and permission probe sequence during client initialization:

1. **Ping Check**: Executes `rawClient.Ping(ctx, ...)` as the first connectivity check to verify basic transport reachability. When targeting Google Cloud Firestore (endpoints containing `firestore.goog`), standard MongoDB admin ping commands (`{ping: 1}`) are unsupported; the client automatically substitutes this with a dummy document read (`FindOne` on collection `"__ping__"`), treating `mongo.ErrNoDocuments` as success.
2. **List Collections (Context Timeout)**: Executes `listCollections` bounded by `context.WithTimeout(ctx, socketTimeout)` without the `maxTimeMS` parameter on the command, ensuring proxy and cluster compatibility under Go context cancellation.
3. **List Collections (with `maxTimeMS`)**: Executes `db.RunCommand(ctx, bson.D{{"listCollections", 1}, {"maxTimeMS", socketTimeoutMs}})` where `socketTimeoutMs` is derived from `SocketTimeout` (defaulting to 10s / 10000ms) to validate server-side execution timeout enforcement.
4. **Collection Document Probe**: Selects a target collection from the database (or defaults to `__probe__` for empty databases) and performs a `FindOne` query to verify read access. `mongo.ErrNoDocuments` is treated as a successful probe.

If any step in the probe sequence fails, the client is cleanly disconnected and returns `failed to probe mongodb: <cause>`. This ensures configuration, network, and permission errors are caught immediately at startup; there is no option to bypass these checks.

### Google Cloud Firestore Compatibility

When connecting to Google Cloud Firestore with MongoDB compatibility (where `OHM9996_MONGODB_HOST` or the connection string contains `firestore.goog`, case-insensitive):

- **Automatic Endpoint Detection**: The client inspects the host and connection URI to detect `firestore.goog` endpoints automatically.
- **Dummy-Read Reachability Ping**: Standard MongoDB `{ping: 1}` administrative commands are rejected or unsupported by Firestore endpoints. The client transparently substitutes the ping with a non-mutating single-document read query (`FindOne`) on the `"__ping__"` collection in the target database.
- **Error Handling**: A result of `mongo.ErrNoDocuments` or `nil` proves complete transport reachability, socket communication, TLS negotiation, and authentication without modifying any data. Real transport and network failures are propagated as standard errors.
- **Runtime Ping Routing**: Pinging the client at runtime via `client.Ping(ctx)` automatically routes to the Firestore dummy read query when connected to a Firestore endpoint.

### Public API

The `pkg/mongodb` package provides full MongoDB operational handles without requiring direct imports of official MongoDB Go driver packages (`go.mongodb.org/mongo-driver/v2/mongo` or `go.mongodb.org/mongo-driver/v2/bson`):

- **Types & Aliases**:
  - `mongodb.Client`: Managed client (`type Client = client.Client`) wrapping connection pooling, database resolution, and lifecycle methods (`Database`, `Collection`, `RawClient`, `Ping`, `IsFirestore`, `Disconnect`).
  - `mongodb.Collection`: Collection type alias (`type Collection = mongo.Collection`) exposing collection operations (such as `Find`, `FindOne`, `InsertOne`, `UpdateOne`, `DeleteOne`, `Aggregate`).
- **Sentinel Errors**:
  - `mongodb.ErrNilClient`: Returned when attempting operations on an uninitialized client instance.
  - `mongodb.ErrNilConfig`: Returned when internal configuration resolving is nil.
  - `mongodb.ErrNoDocuments`: Sentinel error alias (`var ErrNoDocuments = mongo.ErrNoDocuments`) returned when a query produces no documents; supports `errors.Is(err, mongodb.ErrNoDocuments)` checks.
- **Process Exit Hook**: Intercepted during testing via `mongodb.SetExitFunc`.
- **Serialization Helpers**:
  - `mongodb.Marshal(val any) ([]byte, error)`: encodes a BSON document without importing the driver's `bson` package.
  - `mongodb.Unmarshal(data []byte, val any) error`: decodes BSON into a target value through the public package.

### BSON Helpers & Document Construction

`pkg/mongodb` exports first-class BSON document type aliases and constructor helpers so consuming applications can construct queries, filters, projections, and aggregation pipelines without importing `go.mongodb.org/mongo-driver/v2/bson`:

- **Type Aliases**:
  - `mongodb.D`: Ordered BSON document (`type D = bson.D`).
  - `mongodb.E`: Single BSON element in a `D` document (`type E = bson.E`).
  - `mongodb.M`: Unordered BSON map (`type M = bson.M`).
  - `mongodb.A`: BSON array (`type A = bson.A`).

- **Constructor Helpers**:
  - `mongodb.NewD(elements ...E) D`: Constructs an ordered BSON document; no arguments produce a non-nil empty document (`{}`).
  - `mongodb.NewE(key string, value any) E`: Constructs a single BSON element with key and value.
  - `mongodb.NewM() M`: Constructs an empty unordered BSON map.
  - `mongodb.NewA(values ...any) A`: Constructs a BSON array; no arguments produce a non-nil empty array (`[]`).

#### Example: BSON Serialization

```go
type UserDocument struct {
	ID   mongodb.ObjectID `bson:"_id"`
	Name string           `bson:"name"`
}

user := UserDocument{ID: mongodb.NewObjectID(), Name: "Ada"}
encoded, err := mongodb.Marshal(user)
if err != nil {
	return err
}

var decoded UserDocument
if err := mongodb.Unmarshal(encoded, &decoded); err != nil {
	return err
}
```

#### Example: Building Queries & Aggregations

```go
import (
	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
)

// Assume client and ctx have been initialized as in the Usage example above.
// Construct an ordered query filter:
filter := mongodb.NewD(
	mongodb.NewE("status", "active"),
	mongodb.NewE("age", mongodb.NewD(mongodb.NewE("$gte", 18))),
	mongodb.NewE("tags", mongodb.NewD(mongodb.NewE("$in", mongodb.NewA("golang", "database")))),
)

// Construct an aggregation pipeline:
pipeline := mongodb.NewA(
	mongodb.NewD(mongodb.NewE("$match", filter)),
	mongodb.NewD(mongodb.NewE("$sort", mongodb.NewD(mongodb.NewE("created_at", -1)))),
	mongodb.NewD(mongodb.NewE("$limit", 10)),
)

// Use directly with collection operations:
cursor, err := client.Collection("users").Aggregate(ctx, pipeline)
```

#### Example: Document Querying & Error Handling

```go
package repository

import (
	"context"
	"errors"

	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
)

type User struct {
	ID    string `bson:"_id,omitempty"`
	Email string `bson:"email"`
	Name  string `bson:"name"`
}

type UserRepository struct {
	coll *mongodb.Collection
}

func NewUserRepository(client *mongodb.Client) *UserRepository {
	return &UserRepository{coll: client.Collection("users")}
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	err := r.coll.FindOne(ctx, mongodb.M{"email": email}).Decode(&user)
	if err != nil {
		if errors.Is(err, mongodb.ErrNoDocuments) {
			return nil, nil // Document not found
		}
		return nil, err
	}
	return &user, nil
}
```
