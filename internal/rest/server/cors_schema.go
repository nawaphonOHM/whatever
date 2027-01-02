package server

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	jsonschema "github.com/nawaphonOHM/whatever/v3/internal/json_schema"
	"github.com/xeipuuv/gojsonschema"
)

const (
	// corsSchemaDraftURL is the dialect gojsonschema supports; the checked-in
	// 2020-12 schema is rewritten to it in memory before compilation.
	corsSchemaDraftURL = "https://json-schema.org/draft-07/schema#"
)

var (
	// compiledCORSSchema caches the schema used to validate CORS configuration.
	compiledCORSSchema *gojsonschema.Schema
	// compiledCORSSchemaOnce ensures the schema is compiled only once.
	compiledCORSSchemaOnce sync.Once
	// ErrCompiledCORSSchema caches any schema compilation error.
	ErrCompiledCORSSchema error
)

// extractEnumVal reads the legacy header enum from the schema definition.
func extractEnumVal(httpHeaders map[string]any) any {
	props, ok := httpHeaders["properties"].(map[string]any)
	if !ok {
		return nil
	}

	return props["enum"]
}

// fixHTTPHeadersDef moves the header enum to an array item definition.
func fixHTTPHeadersDef(defs map[string]any) {
	httpHeaders, ok := defs["http-headers"].(map[string]any)
	if !ok {
		return
	}

	enumVal := extractEnumVal(httpHeaders)
	if enumVal != nil {
		httpHeaders["items"] = map[string]any{"type": "string", "enum": enumVal}
		delete(httpHeaders, "properties")
	}
}

// adaptDefinitions rewrites 2020-12 definitions to the draft-07 form.
func adaptDefinitions(doc map[string]any) {
	defs, ok := doc["$defs"].(map[string]any)
	if !ok {
		return
	}

	doc["definitions"] = defs
	delete(doc, "$defs")
	fixHTTPHeadersDef(defs)
}

// adaptPropertyRef rewrites definition references for the draft-07 schema.
func adaptPropertyRef(propMap map[string]any) {
	if ref, ok := propMap["$ref"].(string); ok {
		propMap["$ref"] = strings.ReplaceAll(ref, "#/$defs/", "#/definitions/")
	}
}

// adaptPropertyPattern normalizes escaped dots in an item pattern.
func adaptPropertyPattern(propMap map[string]any) {
	items, ok := propMap["items"].(map[string]any)
	if !ok {
		return
	}

	if pattern, isString := items["pattern"].(string); isString {
		items["pattern"] = strings.ReplaceAll(pattern, `\\.`, `\.`)
	}
}

// adaptProperty converts a property reference and item pattern in place.
func adaptProperty(propMap map[string]any) {
	adaptPropertyRef(propMap)
	adaptPropertyPattern(propMap)
}

// adaptPropItem converts a property when it is a schema object.
func adaptPropItem(val any) {
	if propMap, ok := val.(map[string]any); ok {
		adaptProperty(propMap)
	}
}

// adaptProperties converts each top-level schema property in place.
func adaptProperties(doc map[string]any) {
	props, ok := doc["properties"].(map[string]any)
	if !ok {
		return
	}

	for _, val := range props {
		adaptPropItem(val)
	}
}

// adaptCORSSchema converts the checked-in CORS schema to draft-07 JSON.
func adaptCORSSchema(raw []byte) ([]byte, error) {
	var doc map[string]any

	err := json.Unmarshal(raw, &doc)
	if err != nil {
		return nil, err
	}

	doc["$schema"] = corsSchemaDraftURL
	adaptDefinitions(doc)
	adaptProperties(doc)

	return json.Marshal(doc)
}

// getCompiledCORSSchema compiles the adapted schema once and caches the result.
func getCompiledCORSSchema() (*gojsonschema.Schema, error) {
	compiledCORSSchemaOnce.Do(func() {
		adapted, err := adaptCORSSchema(jsonschema.CORSSchema)
		if err != nil {
			ErrCompiledCORSSchema = fmt.Errorf("failed to adapt CORS schema: %w", err)
			return
		}

		loader := gojsonschema.NewBytesLoader(adapted)

		compiledCORSSchema, ErrCompiledCORSSchema = gojsonschema.NewSchema(loader)
	})

	if ErrCompiledCORSSchema != nil {
		return nil, fmt.Errorf("%w", ErrCompiledCORSSchema)
	}

	return compiledCORSSchema, nil
}
