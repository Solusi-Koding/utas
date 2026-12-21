# Utas API contract

Backend: Laravel Go v0.4.0 in `backend/`. Frontend: Svelte 5 + shadcn-svelte SPA in `frontend/`, built into `backend/webdist/dist` and embedded in the single binary.

All endpoints return JSON. Times are ISO 8601 strings in UTC (`2026-12-18T12:00:00Z`); the UI shows them in the configured timezone (default `Asia/Jakarta`).

## Conventions

- Session auth (cookie). Every non-GET request to `/api/*` must send header `X-XSRF-TOKEN` with the value of the `XSRF-TOKEN` cookie.
- `401` means not logged in: send the user to `/login`.
- Validation errors: `422` with `{"message": "...", "errors": {"field": ["message"]}}`. Nested fields use dots, e.g. `items.0.text`.
- Other errors: `{"message": "..."}` with 4xx/5xx.
- Dev: Vite on `127.0.0.1:5173` proxies `/api`, `/media` and `/up` to the backend on `127.0.0.1:8000`.

## Auth

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/api/auth/me` | | `{ "user": User \| null }` |
| GET | `/api/auth/providers` | | `{ "google": bool, "password": bool }` |
| POST | `/api/auth/login` | `{ email, password, remember }` | `{ "user": User }` |
| POST | `/api/auth/logout` | | `204` |
| PUT | `/api/auth/password` | `{ current_password, new_password, confirm_password }` | `{ "ok": true }` |

`User = { id, name, email, avatar_url \| null }`

Utas is multi-tenant: every user has a separate workspace (own Threads token, OpenAI key, posts, media, analytics). Nothing is shared between users.

Google sign-in (production): when `providers.google` is true, the login page shows only a "Masuk dengan Google" button, a full-page link (not fetch) to `GET /auth/google/redirect`. The first sign-in creates the account and its empty workspace. The callback redirects to `/` on success, or to `/login?error=<code>` with:

- `google_denied`: the user cancelled at Google
- `google_unverified`: the Google email is not verified
- `google_expired`: the login session expired, try again
- `google_off`: Google sign-in is not configured

`POST /api/auth/login` answers 422 when Google sign-in is on. The email/password form appears only when `providers.password` is true (local development). Hide "Ganti password" in Settings when `password` is false.

## Dashboard

GET `/api/dashboard`

```json
{
  "account": { "connected": true, "username": "demo", "profile_picture_url": "https://...", "followers_count": 1200, "token_expires_at": "..." },
  "counts": { "draft": 3, "scheduled": 2, "published": 10, "failed": 0 },
  "next_scheduled": [Post],
  "recent_published": [Post],
  "last_7_days": { "views": 1234, "likes": 56, "replies": 7, "reposts": 2, "quotes": 1, "shares": 3 },
  "previous_7_days": { "views": 900, "likes": 40, "replies": 5, "reposts": 1, "quotes": 0, "shares": 2 },
  "daily": [{ "date": "2026-12-12", "views": 120, "likes": 8, "replies": 1, "reposts": 0 }],
  "best_hour": { "hour": 9, "avg_views": 4492, "posts": 2 },
  "setup": { "threads": true, "openai": true, "first_post": true, "published": true },
  "replies_open": 3,
  "ideas_open": 2,
  "next_queue_slot": "2026-12-18T05:00:00Z",
  "queue_slots": ["07:00", "12:00", "19:30"]
}
```

`best_hour` is `null` until at least one published post has metrics. `daily` covers the last 7 days in the workspace timezone.

## Queue

Each workspace has daily queue slots (`settings.queue_slots`, local time, default `07:00, 12:00, 19:30`). Queueing a post schedules it at the first slot within the next 60 days that is at least 2 minutes away and not taken by another scheduled post.

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/api/queue/next` | | `{ "next": "...", "slots": ["07:00"], "message"? }` (`next` is null when every slot is taken) |
| POST | `/api/posts/{post}/queue` | | `{ "post": Post }` with `status: "scheduled"`; `409` when already published, `422` when the post is empty or no slot is free |
| POST | `/api/posts/{post}/refresh` | | `{ "post": Post, "added": 1 }`; pulls fresh numbers and replies for one published post. `409` when not published or Threads is not connected, `502` on a Threads error |
| GET | `/api/posts/{post}/export` | | `application/zip` with `naskah.md`, `naskah.html` and `gambar/NN-M.ext`, for review outside the app |

## Ideas

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/api/ideas` | | `{ "data": [Idea] }` unused first, newest first |
| POST | `/api/ideas` | `{ items: [{ text, angle }] }` (1-30) | `201 { "data": [Idea] }` |
| PUT | `/api/ideas/{idea}` | any of `{ text, used }` | `{ "idea": Idea }` |
| DELETE | `/api/ideas/{idea}` | | `204` |

`Idea`: `{ id, text, angle, used_at, created_at }`.

## Replies inbox

Replies to the workspace's published posts are pulled from Threads every 10 minutes (posts from the last 3 days). The owner's own replies are skipped.

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/api/replies?status=open\|answered\|all&post_id=` | | `{ "data": [Reply], "open": 3 }` |
| POST | `/api/replies/refresh` | | `{ "added": 2 }`; also marks replies the owner already answered in the Threads app; `409` when Threads is not connected, `502` on a Threads error |
| POST | `/api/replies/{reply}/answer` | `{ text }` (max 500) | `{ "reply": Reply }`; posts the answer on Threads. `409` if already answered, `502` on a Threads error |
| POST | `/api/replies/{reply}/done` | `{ done: bool }` | `{ "reply": Reply }` |

`Reply`: `{ id, post_id, username, text, permalink, replied_at, answer_text, answered_at, done_at, post_title, post_text }`.

## Posts (a post is one thread/utas: an ordered chain of items)

```ts
type Post = {
  id: number
  title: string
  status: 'draft' | 'scheduled' | 'publishing' | 'published' | 'failed'
  topic_tag: string | null
  scheduled_at: string | null
  published_at: string | null
  error: string | null
  permalink: string | null        // permalink of the first item once published
  items: PostItem[]
  metrics: Metrics | null          // sum over items, null until fetched
  created_at: string
  updated_at: string
}
type PostItem = {
  id: number
  position: number                 // 0-based
  text: string                     // max 500 chars
  media: Media[]                   // 0 = text post, 1 = image, 2..20 = carousel
  threads_media_id: string | null
  permalink: string | null
  metrics: Metrics | null
}
type Media = { id: number, url: string, width: number, height: number, kind: 'upload' | 'composed' }
type Metrics = { views: number, likes: number, replies: number, reposts: number, quotes: number, shares: number, fetched_at: string }
```

| Method | Path | Body / query | Response |
| --- | --- | --- | --- |
| GET | `/api/posts` | `?status=draft&q=&page=1` | `{ "data": [Post], "meta": { "page", "per_page", "total", "last_page" } }` |
| POST | `/api/posts` | `PostInput` | `{ "post": Post }` (201) |
| GET | `/api/posts/{id}` | | `{ "post": Post }` |
| PUT | `/api/posts/{id}` | `PostInput` | `{ "post": Post }` (only draft, scheduled or failed) |
| DELETE | `/api/posts/{id}` | | `204` (deletes local record only) |
| POST | `/api/posts/{id}/schedule` | `{ scheduled_at }` | `{ "post": Post }` (must be in the future) |
| POST | `/api/posts/{id}/unschedule` | | `{ "post": Post }` (back to draft) |
| POST | `/api/posts/{id}/publish` | | `{ "post": Post }` (publish now; can take up to ~2 minutes) |
| POST | `/api/posts/{id}/duplicate` | | `{ "post": Post }` (201, new draft) |

`PostInput = { title, topic_tag, items: [{ text, media_ids: number[] }] }`. At least 1 item, at most 20. Each item needs text or media.

## Schedule (calendar)

GET `/api/schedule?from=2026-12-01&to=2026-12-31` → `{ "data": [Post] }` with every post whose `scheduled_at` or `published_at` falls in the range (dates in the configured timezone, inclusive).

## Media

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/api/media` | `?kind=upload\|composed` (optional) | `{ "data": [Media] }` newest first, max 60 |
| POST | `/api/media` | multipart `file` (jpg/png/webp, max 8 MB) | `{ "media": Media }` (201) |
| DELETE | `/api/media/{id}` | | `204` |
| GET | `/media/{name}` | public, no auth (Threads fetches images from here) | image bytes |

## Composer (1:1 image: screenshot left with a marker, zoom card right, big text)

The source must be an uploaded `Media` (usually a phone screenshot). Boxes are `[x0, y0, x1, y1]` in source image pixels.

POST `/api/compose/preview` → `image/jpeg` bytes (not saved).
POST `/api/compose` → `{ "media": Media }` (201, kind `composed`).

Body (both):

```json
{
  "source_id": 12,
  "target": [72, 820, 112, 834],
  "crop": [0, 786, 210, 866],
  "big": "4,3 W",
  "line1": "listrik Mac mini\npas lagi kerja",
  "line2": "diremote dari HP,\nAI-nya lagi ngoding",
  "label": "1 / 3",
  "accent": "#FFCC00",
  "enhance": true
}
```

- `crop` must contain `target`. If `crop` is omitted the server pads `target` automatically.
- `enhance: true` upscales the zoom with Real-ESRGAN when available (slower, ~2-10 s); otherwise Lanczos.
- Output is 1080x1080 JPEG.

## AI (OpenAI)

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| POST | `/api/ai/thread` | `{ brief, facts, count, media_ids }` | `{ "title", "topic_tag", "items": [{ "text", "image_hint" }], "hooks": [string] }` |
| POST | `/api/ai/rewrite` | `{ text, instruction }` | `{ "text" }` |
| POST | `/api/ai/overlay` | `{ brief, media_id, focus }` | `{ "big", "line1", "line2" }` |
| POST | `/api/ai/picture` | `{ mode: "generate"\|"edit", text, hint, instruction, size: "square"\|"portrait"\|"landscape", media_ids }` | `201 { "media": Media }` (kind `ai`). `edit` sends the owner's photos to the image edit endpoint and needs `media_ids`. Model from `OPENAI_IMAGE_MODEL` |
| POST | `/api/ai/design` | `{ text, hint, instruction, previous, size, media_ids }` | `{ "html", "width", "height" }`: an HTML card the browser renders and uploads through `POST /api/media`. `previous` revises an earlier design. Scripts and inline handlers are stripped |
| POST | `/api/ai/ideas` | `{ topic, facts, count }` (count 3-12, default 8) | `{ "ideas": [{ "text", "angle" }] }` |
| POST | `/api/ai/replies/{reply}` | | `{ "answers": [string] }` (short answer drafts) |

- `brief`: what the thread is about, in the user's words. `facts`: optional bullet facts. `count`: number of posts (2-10, default 6). `media_ids`: optional screenshots the model can read (vision).
- The server applies the writing rules (casual Indonesian Threads voice, no em dash, no invented facts, max 500 chars per post).
- `503` with `{"message"}` when the OpenAI key is not configured.

## Analytics

| Method | Path | Query | Response |
| --- | --- | --- | --- |
| GET | `/api/analytics/summary` | `?days=30` (7, 30, 90) | see below |
| GET | `/api/analytics/posts` | `?days=30&sort=views` (views, likes, replies, reposts, published_at) | `{ "data": [{ "post": Post, "metrics": Metrics }] }` |
| POST | `/api/analytics/refresh` | | `{ "ok": true }` (pulls fresh numbers from Threads now) |

Summary response:

```json
{
  "totals": { "views": 0, "likes": 0, "replies": 0, "reposts": 0, "quotes": 0, "shares": 0 },
  "previous": { "views": 0, "likes": 0, "replies": 0, "reposts": 0, "quotes": 0, "shares": 0 },
  "followers": { "current": 1200, "change": 34 },
  "daily": [{ "date": "2026-12-01", "views": 120, "likes": 4, "replies": 1, "reposts": 0, "quotes": 0, "followers": 1180 }],
  "best_hours": [{ "hour": 20, "posts": 4, "avg_views": 900 }],
  "refreshed_at": "..."
}
```

`previous` is the same-length period before, for "+12%" badges. `best_hours` uses local-time hours of published posts.

## Settings

GET `/api/settings`

```json
{
  "threads": { "connected": true, "user_id": "123", "username": "demo", "profile_picture_url": "...", "token_expires_at": "...", "has_token": true },
  "openai": { "has_key": true, "model": "gpt-5" },
  "writing_style": "extra rules the AI must follow",
  "default_topic_tag": "Kerja Remote",
  "timezone": "Asia/Jakarta",
  "enhancer": { "available": true },
  "queue_slots": ["07:00", "12:00", "19:30"]
}
```

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| PUT | `/api/settings` | any of `{ threads_access_token, openai_api_key, openai_model, writing_style, default_topic_tag, timezone, queue_slots }` | same as GET. Secret fields are write-only; send `""` or omit to keep the stored value. |
| POST | `/api/settings/threads/test` | | `{ "ok": true, "username": "..." }` |
| POST | `/api/settings/threads/refresh` | | `{ "ok": true, "token_expires_at": "..." }` |
| POST | `/api/settings/openai/test` | | `{ "ok": true, "model": "..." }` |

`queue_slots`: 1-12 times as `HH:MM`, sorted and deduplicated by the server.

The Threads token needs `threads_basic`, `threads_content_publish`, `threads_manage_insights`, `threads_read_replies` and `threads_manage_replies`.

## Account

DELETE `/api/account` with `{ confirm: "<the account email>" }` deletes the user and everything in the workspace (posts, media files, ideas, replies, settings), then logs out. `422` when `confirm` does not match.

## Health

GET `/up` → `{ "status": "ok" }`
