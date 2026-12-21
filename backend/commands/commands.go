package commands

import (
	"context"

	"go.laravel.com/db"
)

func Checkpoint(ctx context.Context) error {
	_, err := db.Exec(ctx, "pragma wal_checkpoint(TRUNCATE)")
	return err
}
