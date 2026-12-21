package settings

import (
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/ai"
	"app/compose"
	"app/models"
	"app/posts"
	"app/services"
	"app/threads"
)

type threadsView struct {
	Connected      bool       `json:"connected"`
	UserID         string     `json:"user_id"`
	Username       string     `json:"username"`
	Picture        string     `json:"profile_picture_url"`
	TokenExpiresAt *time.Time `json:"token_expires_at"`
	HasToken       bool       `json:"has_token"`
}

type view struct {
	Threads         threadsView    `json:"threads"`
	OpenAI          map[string]any `json:"openai"`
	WritingStyle    string                 `json:"writing_style"`
	DefaultTopicTag string                 `json:"default_topic_tag"`
	CTASnippet      string                 `json:"cta_snippet"`
	ReplyTemplates  []models.ReplyTemplate `json:"reply_templates"`
	Timezone        string                 `json:"timezone"`
	QueueSlots      []string       `json:"queue_slots"`
	Enhancer        map[string]any `json:"enhancer"`
}

func present(r *web.Request, s models.Setting) view {
	svc := services.From(r)
	hasToken := s.ThreadsTokenValue() != ""
	modelName := s.OpenAIModel
	if modelName == "" {
		modelName = svc.OpenAIModel
	}
	var templates []models.ReplyTemplate
	if s.ReplyTemplates != nil {
		templates = s.ReplyTemplates.V
	}
	if templates == nil {
		templates = []models.ReplyTemplate{}
	}
	return view{
		Threads: threadsView{
			Connected: hasToken && s.ThreadsUserID != "", UserID: s.ThreadsUserID, Username: s.ThreadsUsername,
			Picture: s.ThreadsPicture, TokenExpiresAt: s.ThreadsTokenExpiresAt, HasToken: hasToken,
		},
		OpenAI:          map[string]any{"has_key": s.OpenAIKeyValue() != "", "model": modelName},
		WritingStyle:    s.WritingStyle,
		DefaultTopicTag: s.DefaultTopicTag,
		CTASnippet:      s.CTASnippet,
		ReplyTemplates:  templates,
		Timezone:        s.Location().String(),
		QueueSlots:      s.Slots(),
		Enhancer:        map[string]any{"available": Enhancer(r).Available()},
	}
}

func Enhancer(r *web.Request) compose.Enhancer {
	svc := services.From(r)
	return compose.Enhancer{Bin: svc.EnhancerBin, Models: svc.EnhancerModel}
}

func Show(r *web.Request) *web.Response {
	s, err := models.LoadSetting(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(present(r, s))
}

type Form struct {
	ThreadsAccessToken *string   `json:"threads_access_token"`
	OpenAIKey          *string   `json:"openai_api_key"`
	OpenAIModel        *string   `json:"openai_model"`
	WritingStyle       *string                 `json:"writing_style"`
	DefaultTopicTag    *string                 `json:"default_topic_tag"`
	CTASnippet         *string                 `json:"cta_snippet"`
	ReplyTemplates     *[]models.ReplyTemplate `json:"reply_templates"`
	Timezone           *string                 `json:"timezone"`
	QueueSlots         *[]string `json:"queue_slots"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Bind[Form]()
	if err != nil {
		return web.Fail(err)
	}
	s, err := models.LoadSetting(r)
	if err != nil {
		return web.Fail(err)
	}
	values := db.Values{}
	if form.Timezone != nil {
		tz := strings.TrimSpace(*form.Timezone)
		if _, err := time.LoadLocation(tz); err != nil || tz == "" {
			return web.Invalid("timezone", "Zona waktu tidak dikenal.")
		}
		values["timezone"] = tz
	}
	if form.QueueSlots != nil {
		slots, ok := posts.CleanSlots(*form.QueueSlots)
		if !ok {
			return web.Invalid("queue_slots", "Jam antrean harus format JJ:MM, tidak boleh dobel, maksimal 12.")
		}
		values["queue_slots"] = db.NewJSON(slots)
	}
	if form.OpenAIModel != nil {
		values["openai_model"] = strings.TrimSpace(*form.OpenAIModel)
	}
	if form.WritingStyle != nil {
		values["writing_style"] = strings.TrimSpace(*form.WritingStyle)
	}
	if form.DefaultTopicTag != nil {
		values["default_topic_tag"] = strings.TrimSpace(*form.DefaultTopicTag)
	}
	if form.CTASnippet != nil {
		values["cta_snippet"] = strings.TrimSpace(*form.CTASnippet)
	}
	if form.ReplyTemplates != nil {
		var cleaned []models.ReplyTemplate
		for _, t := range *form.ReplyTemplates {
			label := strings.TrimSpace(t.Label)
			text := strings.TrimSpace(t.Text)
			if label == "" || text == "" {
				continue
			}
			id := strings.TrimSpace(t.ID)
			if id == "" {
				id = label
			}
			cleaned = append(cleaned, models.ReplyTemplate{ID: id, Label: label, Text: text})
			if len(cleaned) >= 20 {
				break
			}
		}
		if cleaned == nil {
			cleaned = []models.ReplyTemplate{}
		}
		values["reply_templates"] = db.NewJSON(cleaned)
	}
	if form.OpenAIKey != nil && strings.TrimSpace(*form.OpenAIKey) != "" {
		values["openai_key_encrypted"] = strings.TrimSpace(*form.OpenAIKey)
	}
	if form.ThreadsAccessToken != nil && strings.TrimSpace(*form.ThreadsAccessToken) != "" {
		token := strings.TrimSpace(*form.ThreadsAccessToken)
		profile, err := threads.NewClient(token).Me(r)
		if err != nil {
			return web.Invalid("threads_access_token", "Token ditolak: "+err.Error())
		}
		taken, err := db.Table("settings").WhereEq("threads_user_id", profile.ID).Where("user_id", "<>", s.UserID).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if taken {
			return web.Invalid("threads_access_token", "Akun Threads @"+profile.Username+" sudah terhubung ke pengguna Utas lain.")
		}
		values["threads_token_encrypted"] = token
		values["threads_user_id"] = profile.ID
		values["threads_username"] = profile.Username
		values["threads_picture"] = profile.Picture
		// A freshly generated long-lived token lasts 60 days; the daily refresh keeps it alive after that.
		values["threads_token_expires_at"] = time.Now().UTC().Add(60 * 24 * time.Hour)
	}
	if len(values) > 0 {
		if err := model.Update(r, &s, values); err != nil {
			return web.Fail(err)
		}
	}
	return web.JSON(present(r, s))
}

func TestThreads(r *web.Request) *web.Response {
	client, s, err := threads.FromSettings(r)
	if err != nil {
		return web.JSON(map[string]any{"message": err.Error()}).WithStatus(422)
	}
	profile, err := client.Me(r)
	if err != nil {
		return web.JSON(map[string]any{"message": err.Error()}).WithStatus(422)
	}
	if err := model.Update(r, &s, db.Values{"threads_user_id": profile.ID, "threads_username": profile.Username, "threads_picture": profile.Picture}); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"ok": true, "username": profile.Username})
}

func RefreshThreads(r *web.Request) *web.Response {
	client, s, err := threads.FromSettings(r)
	if err != nil {
		return web.JSON(map[string]any{"message": err.Error()}).WithStatus(422)
	}
	if err := posts.Renew(r, client, s); err != nil {
		return web.JSON(map[string]any{"message": err.Error()}).WithStatus(422)
	}
	s, err = models.LoadSetting(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"ok": true, "token_expires_at": s.ThreadsTokenExpiresAt})
}

func TestOpenAI(r *web.Request) *web.Response {
	client, err := ai.FromSettings(r)
	if err != nil {
		return web.JSON(map[string]any{"message": err.Error()}).WithStatus(422)
	}
	if err := client.Ping(r); err != nil {
		return web.JSON(map[string]any{"message": err.Error()}).WithStatus(422)
	}
	return web.JSON(map[string]any{"ok": true, "model": client.Model})
}
