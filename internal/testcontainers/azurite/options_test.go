// This is the text that must appear at the top of source files.

package azurite

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
)

type (
	// The dummy supplies a no-op Testcontainers option.
	dummyCustomizer struct{}
)

// Customize leaves the request unchanged.
func (*dummyCustomizer) Customize(*testcontainers.GenericContainerRequest) error {
	return nil
}

// TestDefaultOptions verifies the default image and empty settings.
func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()
	require.NotNil(t, opts)
	assert.Equal(t, DefaultImage, opts.Image)
	assert.NotNil(t, opts.Env)
	assert.Empty(t, opts.ContainerOptions)
}

// TestNewOptions_DefaultsAndNil verifies that nil options leave defaults intact.
func TestNewOptions_DefaultsAndNil(t *testing.T) {
	var nilOption Option

	opts := NewOptions(nil, nilOption)
	require.NotNil(t, opts)
	assert.Equal(t, DefaultImage, opts.Image)
	assert.NotNil(t, opts.Env)
}

// TestWithImage verifies that the image can be overridden.
func TestWithImage(t *testing.T) {
	opts := NewOptions(WithImage("custom-azurite:latest"))
	assert.Equal(t, "custom-azurite:latest", opts.Image)
}

// TestWithEnv verifies that multiple environment options are retained.
func TestWithEnv(t *testing.T) {
	opts := NewOptions(WithEnv("FOO", "BAR"), WithEnv("BAZ", "QUX"))
	assert.Equal(t, "BAR", opts.Env["FOO"])
	assert.Equal(t, "QUX", opts.Env["BAZ"])
}

// TestWithEnv_NilEnv verifies that a missing environment map is initialized.
func TestWithEnv_NilEnv(t *testing.T) {
	opts := &Options{}
	WithEnv("KEY", "VALUE")(opts)
	assert.Equal(t, "VALUE", opts.Env["KEY"])
}

// TestWithContainerOptionsAndBuildCustomizers checks the resulting customizers.
func TestWithContainerOptionsAndBuildCustomizers(t *testing.T) {
	customizer := &dummyCustomizer{}
	opts := NewOptions(WithEnv("KEY", "VALUE"), WithContainerOptions(customizer, nil))
	customizers := buildCustomizers(opts)
	require.Len(t, customizers, 2)
	assert.Same(t, customizer, customizers[1])
}
