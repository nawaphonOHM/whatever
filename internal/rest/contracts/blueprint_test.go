// This is the text that must appear at the top of source files.

package contracts_test

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/stretchr/testify/assert"
)

const (
	// Prefix for the first test API group.
	prefixV1 = "/v1"
	// Prefix for the replacement test API group.
	prefixV2 = "/v2"
)

// TestMetaNewAndGetters checks the metadata builder's initial and stored values.
func TestMetaNewAndGetters(t *testing.T) {
	meta := contracts.NewMeta()
	assert.NotNil(t, meta)
	assert.Empty(t, meta.CorsPath())

	meta.WithCorsPath("/path/to/cors.yaml")
	assert.Equal(t, "/path/to/cors.yaml", meta.CorsPath())
}

// TestMetaNilReceiver checks that a nil metadata receiver has no CORS path.
func TestMetaNilReceiver(t *testing.T) {
	var meta *contracts.Meta

	assert.Empty(t, meta.CorsPath())
}

// TestBluePrintNewAndGetters checks the blueprint builder's stored values.
func TestBluePrintNewAndGetters(t *testing.T) {
	bp := contracts.NewBluePrint()
	assert.NotNil(t, bp)
	assert.Nil(t, bp.Meta())
	assert.Nil(t, bp.Apis())

	meta := contracts.NewMeta()
	api := &contracts.RRestAPIRegistration{Prefix: "/test"}
	bp.WithMeta(meta).WithAPIs(api)

	assert.Same(t, meta, bp.Meta())
	assert.Equal(t, []*contracts.RRestAPIRegistration{api}, bp.Apis())
}

// TestBluePrintWithAPIsReplace checks that assigning APIs replaces existing groups.
func TestBluePrintWithAPIsReplace(t *testing.T) {
	api1 := &contracts.RRestAPIRegistration{Prefix: prefixV1}
	api2 := &contracts.RRestAPIRegistration{Prefix: prefixV2}
	bp := contracts.NewBluePrint().WithAPIs(api1)
	assert.Len(t, bp.Apis(), 1)

	bp.WithAPIs(api2)
	assert.Equal(t, []*contracts.RRestAPIRegistration{api2}, bp.Apis())
}

// TestBluePrintAddAPIs checks that additional API groups are appended.
func TestBluePrintAddAPIs(t *testing.T) {
	api1 := &contracts.RRestAPIRegistration{Prefix: prefixV1}
	api2 := &contracts.RRestAPIRegistration{Prefix: prefixV2}
	bp := contracts.NewBluePrint().WithAPIs(api1).AddAPIs(api2)

	assert.Equal(t, []*contracts.RRestAPIRegistration{api1, api2}, bp.Apis())
}

// TestBluePrintImmutability checks copies on assignment and retrieval.
func TestBluePrintImmutability(t *testing.T) {
	api1 := &contracts.RRestAPIRegistration{Prefix: prefixV1}
	apis := []*contracts.RRestAPIRegistration{api1}
	bp := contracts.NewBluePrint().WithAPIs(apis...)

	apis[0] = &contracts.RRestAPIRegistration{Prefix: "/mutated"}
	assert.Equal(t, prefixV1, string(bp.Apis()[0].Prefix))

	got := bp.Apis()

	got[0] = &contracts.RRestAPIRegistration{Prefix: "/mutated2"}
	assert.Equal(t, prefixV1, string(bp.Apis()[0].Prefix))
}

// TestBluePrintNilReceiver checks the getters on a nil blueprint.
func TestBluePrintNilReceiver(t *testing.T) {
	var bp *contracts.BluePrint

	assert.Nil(t, bp.Meta())
	assert.Nil(t, bp.Apis())
}

// TestBluePrintFluentChaining checks that builder methods can be chained.
func TestBluePrintFluentChaining(t *testing.T) {
	meta := contracts.NewMeta().WithCorsPath("/configs/cors.yaml")
	api := &contracts.RRestAPIRegistration{Prefix: "/api"}

	bp := contracts.NewBluePrint().WithMeta(meta).WithAPIs(api)
	assert.Equal(t, "/configs/cors.yaml", bp.Meta().CorsPath())
	assert.Len(t, bp.Apis(), 1)
}
