package auth_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vicbl/pulsar/internal/auth"
)

func newTestService() *auth.Service {
	return auth.NewService("super-secret-key-for-tests", 15*time.Minute, 7*24*time.Hour)
}

func TestGenerateAndValidateAccessToken(t *testing.T) {
	svc := newTestService()
	userID := "user-abc-123"

	token, err := svc.GenerateAccessToken(userID)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	claims, err := svc.Validate(token)
	require.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
}

func TestValidate_TamperedToken(t *testing.T) {
	svc := newTestService()
	token, _ := svc.GenerateAccessToken("user-123")

	// flip the last byte of the signature
	tampered := token[:len(token)-1] + "X"
	_, err := svc.Validate(tampered)
	assert.ErrorIs(t, err, auth.ErrInvalidToken)
}

func TestValidate_WrongSecret(t *testing.T) {
	signer := auth.NewService("secret-a", 15*time.Minute, 7*24*time.Hour)
	verifier := auth.NewService("secret-b", 15*time.Minute, 7*24*time.Hour)

	token, _ := signer.GenerateAccessToken("user-123")
	_, err := verifier.Validate(token)
	assert.ErrorIs(t, err, auth.ErrInvalidToken)
}

func TestValidate_ExpiredToken(t *testing.T) {
	svc := auth.NewService("secret", -time.Second, 7*24*time.Hour)
	token, _ := svc.GenerateAccessToken("user-123")

	// the TTL is -1s so the token is already expired at issue time
	_, err := svc.Validate(token)
	assert.ErrorIs(t, err, auth.ErrExpiredToken)
}

func TestContextRoundtrip(t *testing.T) {
	ctx := auth.ContextWithUserID(t.Context(), "user-xyz")
	id, ok := auth.UserIDFromContext(ctx)
	assert.True(t, ok)
	assert.Equal(t, "user-xyz", id)
}
