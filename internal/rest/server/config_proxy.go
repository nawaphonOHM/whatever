package server

// ProxyFields defines upstream proxy and forwarded header settings.
type ProxyFields struct {
	TrustedProxies      []string `env:"TRUSTED_PROXIES"`
	RemoteIPHeaders     []string `env:"REMOTE_IP_HEADERS"`
	ForwardedByClientIP bool     `env:"FORWARDED_BY_CLIENT_IP" envDefault:"true"`
}

func defaultProxyFields() ProxyFields {
	return ProxyFields{
		ForwardedByClientIP: true,
		RemoteIPHeaders:     []string{"X-Forwarded-For", "X-Real-IP"},
		TrustedProxies:      nil,
	}
}
