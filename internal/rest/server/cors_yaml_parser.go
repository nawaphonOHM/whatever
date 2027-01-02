package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/goccy/go-yaml"
)

var (
	// ErrMultipleYAMLDocuments identifies trailing content after the first YAML document.
	ErrMultipleYAMLDocuments = errors.New("multiple documents or trailing content detected")
	// ErrUnsupportedCORSConfigFormat identifies an unsupported CORS configuration file suffix.
	ErrUnsupportedCORSConfigFormat = errors.New("unsupported CORS configuration file format")
)

// checkTrailingContent rejects additional YAML documents or trailing content.
func checkTrailingContent(path string, dec *yaml.Decoder) error {
	var extra any

	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return fmt.Errorf("%w in %q", ErrMultipleYAMLDocuments, path)
	}

	return nil
}

// unmarshalYAMLCFG decodes YAML CORS settings into their typed representation.
func unmarshalYAMLCFG(path string, data []byte) (*CORSFileConfig, error) {
	var fileCfg CORSFileConfig

	if err := yaml.UnmarshalWithOptions(data, &fileCfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal YAML CORS configuration %q: %w", path, err)
	}

	return &fileCfg, nil
}

// decodeYAMLCORS decodes exactly one YAML document.
func decodeYAMLCORS(path string, data []byte) (any, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))

	var doc any

	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("failed to parse YAML CORS configuration %q: %w", path, err)
	}

	if err := checkTrailingContent(path, dec); err != nil {
		return nil, err
	}

	return doc, nil
}

// convertYAMLDocToJSON converts the document and validates it against the CORS schema.
func convertYAMLDocToJSON(path string, doc any) ([]byte, error) {
	jsonData, err := json.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("failed to convert YAML CORS configuration %q to JSON: %w", path, err)
	}

	return jsonData, validateCORSJSON(path, jsonData)
}

// parseYAMLCORS validates and decodes YAML CORS settings.
func parseYAMLCORS(path string, data []byte) ([]byte, *CORSFileConfig, error) {
	doc, err := decodeYAMLCORS(path, data)
	if err != nil {
		return nil, nil, err
	}

	jsonData, err := convertYAMLDocToJSON(path, doc)
	if err != nil {
		return nil, nil, err
	}

	fileCfg, err := unmarshalYAMLCFG(path, data)

	return jsonData, fileCfg, err
}

// isYAMLExtension reports whether ext is a supported YAML suffix.
func isYAMLExtension(ext string) bool {
	return ext == ".yaml" || ext == ".yml"
}

// parseCORSFile chooses the parser from the configuration file extension.
func parseCORSFile(path string, data []byte) ([]byte, *CORSFileConfig, error) {
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".json" {
		return parseJSONCORS(path, data)
	}

	if isYAMLExtension(ext) {
		return parseYAMLCORS(path, data)
	}

	return nil, nil, fmt.Errorf("%w %q (expected .json or .yaml)", ErrUnsupportedCORSConfigFormat, path)
}
