// This is the text that must appear at the top of source files.

package firestore_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/testcontainers/firestore"
)

// TestNewContainer_Defaults verifies the fallback options for a nil configuration.
func TestNewContainer_Defaults(t *testing.T) {
	c := firestore.NewContainer(nil, nil)
	require.NotNil(t, c)
	assert.Equal(t, firestore.DefaultProjectID, c.ProjectID())
	assert.False(t, c.DatastoreMode())
	assert.Nil(t, c.RawContainer())
}

// TestNewContainer_WithOptions verifies stored metadata without a running backend.
func TestNewContainer_WithOptions(t *testing.T) {
	opts := &firestore.Options{
		ProjectID:     "custom-project-id",
		DatastoreMode: true,
	}
	c := firestore.NewContainer(nil, opts)
	require.NotNil(t, c)
	assert.Equal(t, "custom-project-id", c.ProjectID())
	assert.True(t, c.DatastoreMode())
	assert.Nil(t, c.RawContainer())
}
