package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateRandomCode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		bodyLen   int
		expectErr bool
	}{
		{
			name:      "success",
			bodyLen:   5,
			expectErr: false,
		},
		{
			name:      "error: zero length",
			bodyLen:   0,
			expectErr: true,
		},
		{
			name:      "error: negative length",
			bodyLen:   -3,
			expectErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			code, err := GenerateRandomCode(tc.bodyLen)

			if tc.expectErr {
				require.Error(t, err)
				assert.Empty(t, code)
			} else {
				require.NoError(t, err)
				assert.Len(t, code, tc.bodyLen+1) // +1 for prefix
				assert.Contains(t, TempCodePrefixes, string(code[0]))
				for _, ch := range code[1:] {
					assert.Contains(t, alphabet, string(ch))
				}
			}
		})
	}
}
