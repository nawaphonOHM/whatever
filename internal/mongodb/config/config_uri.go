// This is the text that must appear at the top of source files.

package config

import (
	"fmt"
	"net/url"
	"strings"
)

const (
	// defaultFirestorePort is the Firestore MongoDB compatibility endpoint port.
	defaultFirestorePort = 443
)

// buildUserInfo constructs user credentials for connection URI.
func (mc *Config) buildUserInfo() *url.Userinfo {
	if mc.Username != "" || mc.Password != "" {
		return url.UserPassword(mc.Username, mc.Password)
	}

	return nil
}

// resolvePort returns effective connection port for URI.
func (mc *Config) resolvePort() int {
	if mc.IsFirestore() {
		return mc.resolveFirestorePort()
	}

	return mc.Port
}

// resolveFirestorePort returns 443 for default or unspecified ports on Firestore.
func (mc *Config) resolveFirestorePort() int {
	if mc.Port == 0 || mc.Port == defaultPort {
		return defaultFirestorePort
	}

	return mc.Port
}

// isHostWithPort reports whether the host already includes a port or uses SRV discovery.
func (mc *Config) isHostWithPort() bool {
	return mc.Protocol == ProtocolMongoDBSrv || strings.Contains(mc.Host, ":")
}

// buildHost constructs host and optional port for connection URI.
func (mc *Config) buildHost() string {
	if mc.isHostWithPort() || mc.resolvePort() == 0 {
		return mc.Host
	}

	return fmt.Sprintf("%s:%d", mc.Host, mc.resolvePort())
}

// appendAuthSourceQuery adds optional authSource parameter.
func (mc *Config) appendAuthSourceQuery(query string) string {
	if mc.AuthSource != "" {
		return fmt.Sprintf("%s&authSource=%s", query, url.QueryEscape(mc.AuthSource))
	}

	return query
}

// appendAppNameQuery adds optional appName parameter.
func (mc *Config) appendAppNameQuery(query string) string {
	if mc.AppName != "" {
		return fmt.Sprintf("%s&appName=%s", query, url.QueryEscape(mc.AppName))
	}

	return query
}

// resolveUUIDRep returns effective UUID representation.
func (mc *Config) resolveUUIDRep() string {
	if mc.UUIDRepresentation == "" {
		return UUIDRepresentationUnspecified
	}

	return mc.UUIDRepresentation
}

// buildQuery constructs query string for connection URI.
func (mc *Config) buildQuery(enableTLS bool) string {
	if mc.IsFirestore() {
		return mc.buildFirestoreQuery()
	}

	query := fmt.Sprintf("uuidRepresentation=%s&tls=%t", url.QueryEscape(mc.resolveUUIDRep()), enableTLS)

	query = mc.appendAuthSourceQuery(query)

	return mc.appendAppNameQuery(query)
}

// buildFirestoreQuery constructs query string for Firestore connection URI.
func (mc *Config) buildFirestoreQuery() string {
	query := fmt.Sprintf(
		"uuidRepresentation=%s&tls=true&loadBalanced=true&retryWrites=false&authMechanism=SCRAM-SHA-256",
		url.QueryEscape(mc.resolveUUIDRep()),
	)

	query = mc.appendAuthSourceQuery(query)

	return mc.appendAppNameQuery(query)
}

// IsFirestoreURL reports whether the provided host or URI targets Google Cloud Firestore.
func IsFirestoreURL(target string) bool {
	return strings.Contains(strings.ToLower(target), "firestore.goog")
}

// IsFirestore reports whether the configuration targets Google Cloud Firestore.
func (mc *Config) IsFirestore() bool {
	if mc == nil {
		return false
	}

	return IsFirestoreURL(mc.Host)
}

// buildURIFromFields constructs a standard MongoDB connection URI string based on
// the configuration parameters and the enableTLS flag.
func (mc *Config) buildURIFromFields(enableTLS bool) string {
	proto := mc.Protocol
	if proto == "" {
		proto = ProtocolMongoDB
	}

	uri := &url.URL{
		Scheme:   proto,
		User:     mc.buildUserInfo(),
		Host:     mc.buildHost(),
		Path:     "/",
		RawQuery: mc.buildQuery(enableTLS),
	}

	return uri.String()
}

// BuildURI constructs a standard MongoDB connection URI string based on
// the configuration parameters and the enableTLS flag.
func (mc *Config) BuildURI(enableTLS bool) string {
	return mc.buildURIFromFields(enableTLS)
}
