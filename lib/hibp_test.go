package securepassword

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckHIBPPasswordHash(t *testing.T) {
	randomPass, err := NewSecurePassword().GeneratePassword(96, true)
	require.NoError(t, err)

	for password, err := range map[string]error{
		"password": ErrPasswordInBreach, // >52M matches as of 2026
		randomPass: nil,                 // random 96c password with special chars is VERY unlikely to be leaked
	} {
		assert.ErrorIs(t, CheckHIBPPasswordHash(password), err)
	}
}
