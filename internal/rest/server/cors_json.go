package server

import (
	"encoding/json"
	"fmt"
)

// UnmarshalJSON preserves the hyphenated property names in the CORS schema.
func (cfg *CORSFileConfig) UnmarshalJSON(data []byte) error {
	// Decode raw values so the legacy hyphenated schema names remain accepted.
	var values map[string]json.RawMessage
	if err := json.Unmarshal(data, &values); err != nil {
		return fmt.Errorf("decode CORS configuration: %w", err)
	}
	// Each schema property is decoded into its corresponding public field.
	fields := []struct {
		values *[]string
		name   string
	}{
		{values: &cfg.AllowMethods, name: "allow-methods"},
		{values: &cfg.RequestMethods, name: "request-methods"},
		{values: &cfg.AllowOrigins, name: "allow-origins"},
		{values: &cfg.AllowHeaders, name: "allow-headers"},
		{values: &cfg.RequestHeaders, name: "request-headers"},
	}
	// Process in schema order so malformed-field errors are deterministic.
	for _, field := range fields {
		value, ok := values[field.name]
		if !ok {
			continue
		}
		if err := json.Unmarshal(value, field.values); err != nil {
			return fmt.Errorf("decode CORS field %q: %w", field.name, err)
		}
	}
	// Missing properties retain the destination's existing values, as usual.
	return nil
}

// MarshalJSON preserves the hyphenated property names in the CORS schema.
func (cfg CORSFileConfig) MarshalJSON() ([]byte, error) {
	// A map preserves the external keys while struct tags follow camel case.
	values := map[string][]string{
		"allow-methods":   cfg.AllowMethods,
		"request-methods": cfg.RequestMethods,
		"allow-origins":   cfg.AllowOrigins,
		"allow-headers":   cfg.AllowHeaders,
		"request-headers": cfg.RequestHeaders,
	}
	// Marshal the exact schema keys rather than the camel-case struct tags.
	encoded, err := json.Marshal(values)
	if err != nil {
		return nil, fmt.Errorf("encode CORS configuration: %w", err)
	}
	return encoded, nil
}