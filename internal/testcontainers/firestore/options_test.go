// This is the text that must appear at the top of source files.

package firestore

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
)

type (
	// This customizer exercises raw container options.
	dummyCustomizer struct{}
)

// Customize implements testcontainers.ContainerCustomizer.
func (*dummyCustomizer) Customize(*testcontainers.GenericContainerRequest) error {
	return nil
}

// TestDefaultOptions checks the default image, project, and empty options.
func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()
	require.NotNil(t, opts)
	assert.Equal(t, DefaultImage, opts.Image)
	assert.Equal(t, DefaultProjectID, opts.ProjectID)
	assert.False(t, opts.DatastoreMode)
	assert.NotNil(t, opts.Env)
	assert.Empty(t, opts.ContainerOptions)
}

// TestNewOptions_DefaultsAndNil checks that nil functional options are ignored.
func TestNewOptions_DefaultsAndNil(t *testing.T) {
	var nilOption Option

	opts := NewOptions(nil, nilOption)
	require.NotNil(t, opts)
	assert.Equal(t, DefaultImage, opts.Image)
	assert.Equal(t, DefaultProjectID, opts.ProjectID)
	assert.False(t, opts.DatastoreMode)
	assert.NotNil(t, opts.Env)
}

func TestWithImage(t *testing.T) {
	opts := NewOptions(WithImage("custom-firestore:latest"))
	assert.Equal(t, "custom-firestore:latest", opts.Image)
}

func TestWithProjectID(t *testing.T) {
	opts := NewOptions(WithProjectID("my-project"))
	assert.Equal(t, "my-project", opts.ProjectID)
}

// TestWithDatastoreMode covers the implicit, enabled, and disabled settings.
func TestWithDatastoreMode(t *testing.T) {
	opts1 := NewOptions(WithDatastoreMode())
	assert.True(t, opts1.DatastoreMode)

	opts2 := NewOptions(WithDatastoreMode(true))
	assert.True(t, opts2.DatastoreMode)

	opts3 := NewOptions(WithDatastoreMode(false))
	assert.False(t, opts3.DatastoreMode)
}

func TestWithEnv(t *testing.T) {
	opts := NewOptions(WithEnv("FOO", "BAR"), WithEnv("BAZ", "QUX"))
	assert.Equal(t, "BAR", opts.Env["FOO"])
	assert.Equal(t, "QUX", opts.Env["BAZ"])
}

// TestWithEnv_NilEnv checks that an uninitialized environment is allocated.
func TestWithEnv_NilEnv(t *testing.T) {
	opts := &Options{}
	opt := WithEnv("KEY", "VAL")
	opt(opts)
	assert.Equal(t, "VAL", opts.Env["KEY"])
}

// TestWithContainerOptions checks raw customizers and ignored nil entries.
func TestWithContainerOptions(t *testing.T) {
	c1 := &dummyCustomizer{}
	opts := NewOptions(WithContainerOptions(c1, nil))
	require.Len(t, opts.ContainerOptions, 1)
	assert.Equal(t, c1, opts.ContainerOptions[0])
}
