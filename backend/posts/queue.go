package posts

import (
	"context"
	"errors"
	"sort"
	"time"

	"go.laravel.com/db"

	"app/models"
)

var ErrNoSlots = errors.New("Atur jam antrean di Pengaturan dulu.")

// NextSlot is the first queue time from now on that no scheduled post of the owner already uses.
func NextSlot(ctx context.Context, s models.Setting, now time.Time) (time.Time, error) {
	slots := parseSlots(s.Slots())
	if len(slots) == 0 {
		return time.Time{}, ErrNoSlots
	}
	taken, err := db.Table("posts").
		WhereEq("user_id", s.UserID).
		WhereEq("status", models.StatusScheduled).
		Where("scheduled_at", ">", now.UTC()).
		Pluck[time.Time](ctx, "scheduled_at")
	if err != nil {
		return time.Time{}, err
	}
	busy := map[int64]bool{}
	for _, t := range taken {
		busy[t.Unix()/60] = true
	}
	loc := s.Location()
	local := now.In(loc)
	for day := 0; day < 60; day++ {
		d := local.AddDate(0, 0, day)
		for _, m := range slots {
			at := time.Date(d.Year(), d.Month(), d.Day(), m/60, m%60, 0, 0, loc)
			if at.After(now.Add(2*time.Minute)) && !busy[at.Unix()/60] {
				return at.UTC(), nil
			}
		}
	}
	return time.Time{}, errors.New("Antrean 60 hari ke depan sudah penuh.")
}

// parseSlots turns "HH:MM" strings into sorted minutes of the day, skipping bad or repeated values.
func parseSlots(raw []string) []int {
	seen := map[int]bool{}
	var out []int
	for _, v := range raw {
		t, err := time.Parse("15:04", v)
		if err != nil {
			continue
		}
		m := t.Hour()*60 + t.Minute()
		if !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	sort.Ints(out)
	return out
}

// CleanSlots validates and normalises queue times from the settings form.
func CleanSlots(raw []string) ([]string, bool) {
	mins := parseSlots(raw)
	if len(mins) != len(raw) || len(mins) > 12 {
		return nil, false
	}
	out := make([]string, len(mins))
	for i, m := range mins {
		out[i] = time.Date(0, 1, 1, m/60, m%60, 0, 0, time.UTC).Format("15:04")
	}
	return out, true
}
