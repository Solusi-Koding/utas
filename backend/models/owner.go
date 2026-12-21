package models

import "context"

type ownerKey struct{}

// WithOwner runs background work (scheduler, insights sync) as one workspace owner.
func WithOwner(ctx context.Context, userID int64) context.Context {
	return context.WithValue(ctx, ownerKey{}, userID)
}

// OwnerID is the workspace every query is scoped to: the owner set by WithOwner, else the signed-in user.
// It is 0 when neither is set, which matches no rows.
func OwnerID(ctx context.Context) int64 {
	if id, ok := ctx.Value(ownerKey{}).(int64); ok {
		return id
	}
	if u := CurrentUser(ctx); u != nil {
		return u.ID
	}
	return 0
}
