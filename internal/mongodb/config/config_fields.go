// This is the text that must appear at the top of source files.

package config

import (
	"time"
)

type (
	// dur shortens [time.Duration] lines for struct tags.
	dur = time.Duration

	// BaseFields defines core connection endpoint, authentication, and application metadata.
	BaseFields struct {
		// Host is the MongoDB server hostname or seed list.
		Host string `env:"OHM9996_MONGODB_HOST"`
		// Protocol selects the MongoDB URI scheme.
		Protocol string `env:"OHM9996_MONGODB_PROTOCOL" envDefault:"mongodb"`
		// Database is the default database name.
		Database string `env:"OHM9996_MONGODB_DATABASE" envDefault:""`
		// Username is the authentication username.
		Username string `env:"OHM9996_MONGODB_USERNAME" envDefault:""`
		// Password is the authentication password.
		Password string `env:"OHM9996_MONGODB_PASSWORD" envDefault:""`
		// AuthSource is the authentication database.
		AuthSource string `env:"OHM9996_MONGODB_AUTH_SOURCE" envDefault:""`
		// AppName identifies the application to the server.
		AppName string `env:"OHM9996_MONGODB_APP_NAME" envDefault:""`
		// UUIDRepresentation selects the UUID binary encoding.
		UUIDRepresentation string `env:"OHM9996_MONGODB_UUID_REPRESENTATION" envDefault:"unspecified"`
		// Port is the server port, or zero when omitted for SRV connections.
		Port int `env:"OHM9996_MONGODB_PORT" envDefault:"27017"`
	}

	// TimeoutFields defines operation and lifecycle timeout settings for MongoDB.
	TimeoutFields struct {
		// ConnectTimeout limits the time spent establishing a connection.
		ConnectTimeout dur `env:"OHM9996_MONGODB_CONNECT_TIMEOUT" envDefault:"10s"`
		// ServerSelectionTimeout limits the time spent selecting a server.
		ServerSelectionTimeout dur `env:"OHM9996_MONGODB_SERVER_SELECTION_TIMEOUT" envDefault:"5s"`
		// SocketTimeout limits socket operations.
		SocketTimeout dur `env:"OHM9996_MONGODB_SOCKET_TIMEOUT" envDefault:"10s"`
		// MaxConnIdleTime limits how long pooled connections may remain idle.
		MaxConnIdleTime dur `env:"OHM9996_MONGODB_MAX_CONN_IDLE_TIME" envDefault:"10m"`
	}

	// PoolFields defines connection pooling capacity bounds for MongoDB.
	PoolFields struct {
		// MaxPoolSize is the maximum number of pooled connections.
		MaxPoolSize uint64 `env:"OHM9996_MONGODB_MAX_POOL_SIZE" envDefault:"100"`
		// MinPoolSize is the minimum number of pooled connections.
		MinPoolSize uint64 `env:"OHM9996_MONGODB_MIN_POOL_SIZE" envDefault:"5"`
	}
)

const (
	// ProtocolMongoDB selects the standard MongoDB URI scheme.
	ProtocolMongoDB = "mongodb"
	// ProtocolMongoDBSrv selects the DNS SRV MongoDB URI scheme.
	ProtocolMongoDBSrv = "mongodb+srv"

	// UUIDRepresentationUnspecified leaves the UUID representation unspecified.
	UUIDRepresentationUnspecified = "unspecified"
	// UUIDRepresentationStandard uses the standard UUID representation.
	UUIDRepresentationStandard = "standard"
	// UUIDRepresentationCSharpLegacy uses the legacy C# UUID representation.
	UUIDRepresentationCSharpLegacy = "csharpLegacy"
	// UUIDRepresentationJavaLegacy uses the legacy Java UUID representation.
	UUIDRepresentationJavaLegacy = "javaLegacy"
	// UUIDRepresentationPythonLegacy uses the legacy Python UUID representation.
	UUIDRepresentationPythonLegacy = "pythonLegacy"
)
