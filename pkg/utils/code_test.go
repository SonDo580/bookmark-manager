package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncodeBase62(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		val          int64
		expectedCode string
		expectErr    bool
	}{
		{
			name:      "error: val = 0",
			val:       0,
			expectErr: true,
		},
		{
			name:      "error: val < 0",
			val:       -10,
			expectErr: true,
		},
		{
			name:         "val 1 -> prefix: 'i' (1 % 19 = 1), base62: '1'",
			val:          1,
			expectedCode: "i1",
			expectErr:    false,
		},
		{
			name:         "val 62 -> prefix: 'm' (62 % 19 = 5), base62: '10' (62 = 1 * 62 + 0)",
			val:          62,
			expectedCode: "m10",
			expectErr:    false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result, err := EncodeBase62(tc.val)

			if tc.expectErr {
				require.Error(t, err)
				assert.Empty(t, result)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tc.expectedCode, result)
			}
		})
	}
}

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

func TestClassifyCode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		code string
		want CodeSource
	}{
		{
			name: "empty string",
			code: "",
			want: CodeSourceUnknown,
		},
		{
			name: "temp prefix",
			code: "a1234567",
			want: CodeSourceTemp,
		},
		{
			name: "permanent prefix",
			code: "h1234567",
			want: CodeSourcePermanent,
		},
		{
			name: "not valid prefix -> unknown",
			code: "A1234567",
			want: CodeSourceUnknown,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, ClassifyCode(tc.code))
		})
	}
}
