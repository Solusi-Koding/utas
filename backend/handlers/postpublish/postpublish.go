package postpublish

import (
	"errors"
	"strconv"

	"go.laravel.com/web"

	"app/posts"
)

func Store(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("post"), 10, 64)
	if err != nil {
		return web.Abort(404)
	}
	if _, err := posts.Find(r, id); err != nil {
		return web.Fail(err)
	}
	if err := posts.Publish(r, id); errors.Is(err, posts.ErrBusy) {
		return web.JSON(map[string]string{"message": err.Error()}).WithStatus(409)
	}
	// A failed publish is stored on the post itself, so the client reads it from the response.
	p, err := posts.Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	v, err := posts.PresentOne(r, p)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"post": v})
}
