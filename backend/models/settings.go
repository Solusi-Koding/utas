package models

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

var ErrNoOwner = errors.New("no workspace owner in context")

// LoadSetting returns the owner's settings row, creating it on first use.
func LoadSetting(ctx context.Context) (Setting, error) {
	owner := OwnerID(ctx)
	if owner == 0 {
		return Setting{}, ErrNoOwner
	}
	s, err := model.Query[Setting]().WhereEq("user_id", owner).First(ctx)
	if db.IsNotFound(err) {
		s = Setting{UserID: owner, Timezone: "Asia/Jakarta"}
		return s, model.Create(ctx, &s)
	}
	return s, err
}
