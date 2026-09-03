package middleware

import (
	"context"

	type contextKey string

	const userClaimsKey contextKey = "user"

	func WithUserClaims(ctx context.Context, claims *UserClaims) context.Context {
		return context.WithValue(ctx, userClaimsKey, claims)
	}