package aiassisted

import (
	"context"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
)

type contextKey struct{}

// Principal can bind the verified secret digest to the request that presented it.
// Mutating repositories recheck that exact credential under a lock before committing.
type Principal struct {
	User model.User
	ID   string
	hash []byte
}

func (p Principal) Bind(ctx context.Context) context.Context {
	return context.WithValue(ctx, contextKey{}, p.hash)
}

func RequestDigest(ctx context.Context) ([]byte, bool) {
	hash, ok := ctx.Value(contextKey{}).([]byte)
	return hash, ok
}
