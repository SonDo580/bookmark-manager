package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPasswordHelpers(t *testing.T) {
	t.Parallel()

	const password = "secret-password-123"

	hash, err := HashPassword(password)
	require.NoError(t, err)
	require.NotEmpty(t, hash)
	assert.NotEqual(t, password, hash)

	// Matching password
	match, err := CompareHashAndPassword(hash, password)
	require.NoError(t, err)
	assert.True(t, match)

	// Wrong password
	match, err = CompareHashAndPassword(hash, password+"wrong")
	require.NoError(t, err)
	assert.False(t, match)

	// Invalid hash format
	match, err = CompareHashAndPassword("invalid-bcrypt-hash", password)
	require.Error(t, err)
	assert.False(t, match)
}
