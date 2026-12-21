package campaigns

import (
	"context"
	"crypto/rand"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"
	"golang.org/x/crypto/bcrypt"

	"app/models"
	"app/pdfdoc"
	"app/posts"
	"app/services"
)

type Summary struct {
	TotalPosts     int64   `json:"total_posts"`
	PublishedCount int64   `json:"published_count"`
	ScheduledCount int64   `json:"scheduled_count"`
	DraftCount     int64   `json:"draft_count"`
	FailedCount    int64   `json:"failed_count"`
	Views          int64   `json:"views"`
	Likes          int64   `json:"likes"`
	Replies        int64   `json:"replies"`
	Reposts        int64   `json:"reposts"`
	Quotes         int64   `json:"quotes"`
	Shares         int64   `json:"shares"`
	EngagementRate float64 `json:"engagement_rate"`
	AvgViews       int64   `json:"avg_views"`
}

type CampaignView struct {
	ID                 int64     `json:"id"`
	Name               string    `json:"name"`
	ClientName         string    `json:"client_name"`
	Description        string    `json:"description"`
	ShareToken         *string   `json:"share_token"`
	ShareEnabled       bool      `json:"share_enabled"`
	ShareIncludeDrafts bool      `json:"share_include_drafts"`
	HasPin             bool      `json:"has_pin"`
	TargetViews        int64     `json:"target_views"`
	TargetPosts        int       `json:"target_posts"`
	Summary            Summary   `json:"summary"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type Input struct {
	Name               string  `json:"name"`
	ClientName         string  `json:"client_name"`
	Description        string  `json:"description"`
	ShareEnabled       *bool   `json:"share_enabled"`
	ShareIncludeDrafts *bool   `json:"share_include_drafts"`
	Pin                *string `json:"pin"`
	ClearPin           bool    `json:"clear_pin"`
	RegenerateToken    bool    `json:"regenerate_token"`
	TargetViews        *int64  `json:"target_views"`
	TargetPosts        *int    `json:"target_posts"`
	PostIDs            []int64 `json:"post_ids"`
}

func (in *Input) check(isUpdate bool) validation.Errors {
	var errs validation.Errors
	in.Name = strings.TrimSpace(in.Name)
	in.ClientName = strings.TrimSpace(in.ClientName)
	in.Description = strings.TrimSpace(in.Description)

	if !isUpdate || in.Name != "" {
		if in.Name == "" {
			errs.Add("name", "Nama campaign wajib diisi.")
		} else if utf8.RuneCountInString(in.Name) > 120 {
			errs.Add("name", "Nama campaign maksimal 120 karakter.")
		}
	}
	if utf8.RuneCountInString(in.ClientName) > 120 {
		errs.Add("client_name", "Nama brand/agency maksimal 120 karakter.")
	}
	if utf8.RuneCountInString(in.Description) > 2000 {
		errs.Add("description", "Catatan campaign maksimal 2000 karakter.")
	}
	if in.Pin != nil {
		p := strings.TrimSpace(*in.Pin)
		if p != "" && (utf8.RuneCountInString(p) < 4 || utf8.RuneCountInString(p) > 20) {
			errs.Add("pin", "PIN harus 4 sampai 20 karakter.")
		}
	}
	return errs
}

func newToken() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func hashPin(pin string) (*string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(pin), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	s := string(h)
	return &s, nil
}

type summaryAggRow struct {
	CampaignID     int64 `db:"campaign_id"`
	TotalPosts     int64 `db:"total_posts"`
	PublishedCount int64 `db:"published_count"`
	ScheduledCount int64 `db:"scheduled_count"`
	DraftCount     int64 `db:"draft_count"`
	FailedCount    int64 `db:"failed_count"`
	Views          int64 `db:"views"`
	Likes          int64 `db:"likes"`
	Replies        int64 `db:"replies"`
	Reposts        int64 `db:"reposts"`
	Quotes         int64 `db:"quotes"`
	Shares         int64 `db:"shares"`
}

func finalizeSummary(s Summary) Summary {
	interactions := s.Likes + s.Replies + s.Reposts + s.Quotes + s.Shares
	if s.Views > 0 {
		s.EngagementRate = float64(interactions) / float64(s.Views) * 100
	}
	if s.PublishedCount > 0 {
		s.AvgViews = s.Views / s.PublishedCount
	}
	return s
}

func summarizeViews(list []posts.View) Summary {
	var s Summary
	for _, p := range list {
		s.TotalPosts++
		switch p.Status {
		case models.StatusPublished:
			s.PublishedCount++
		case models.StatusScheduled:
			s.ScheduledCount++
		case models.StatusDraft:
			s.DraftCount++
		case models.StatusFailed:
			s.FailedCount++
		}
		if p.Metrics != nil {
			s.Views += p.Metrics.Views
			s.Likes += p.Metrics.Likes
			s.Replies += p.Metrics.Replies
			s.Reposts += p.Metrics.Reposts
			s.Quotes += p.Metrics.Quotes
			s.Shares += p.Metrics.Shares
		}
	}
	return finalizeSummary(s)
}

func presentCampaign(c models.Campaign, s Summary) CampaignView {
	return CampaignView{
		ID:                 c.ID,
		Name:               c.Name,
		ClientName:         c.ClientName,
		Description:        c.Description,
		ShareToken:         c.ShareToken,
		ShareEnabled:       c.ShareEnabled,
		ShareIncludeDrafts: c.ShareIncludeDrafts,
		HasPin:             c.SharePinHash != nil && *c.SharePinHash != "",
		TargetViews:        c.TargetViews,
		TargetPosts:        c.TargetPosts,
		Summary:            s,
		CreatedAt:          c.CreatedAt,
		UpdatedAt:          c.UpdatedAt,
	}
}

func Index(r *web.Request) *web.Response {
	ownerID := models.OwnerID(r)
	list, err := model.Query[models.Campaign]().WhereEq("user_id", ownerID).OrderByRaw("id desc").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	summaries := map[int64]Summary{}
	if len(list) > 0 {
		rows, err := db.Select[summaryAggRow](r, `
			select
				cp.campaign_id as campaign_id,
				count(distinct p.id) as total_posts,
				count(distinct case when p.status = 'published' then p.id end) as published_count,
				count(distinct case when p.status = 'scheduled' then p.id end) as scheduled_count,
				count(distinct case when p.status = 'draft' then p.id end) as draft_count,
				count(distinct case when p.status = 'failed' then p.id end) as failed_count,
				coalesce(sum(im.views), 0) as views,
				coalesce(sum(im.likes), 0) as likes,
				coalesce(sum(im.replies), 0) as replies,
				coalesce(sum(im.reposts), 0) as reposts,
				coalesce(sum(im.quotes), 0) as quotes,
				coalesce(sum(im.shares), 0) as shares
			from campaign_posts cp
			join campaigns c on c.id = cp.campaign_id
			join posts p on p.id = cp.post_id
			left join post_items pi on pi.post_id = p.id
			left join item_metrics im on im.post_item_id = pi.id
			where c.user_id = ?
			group by cp.campaign_id
		`, ownerID)
		if err != nil {
			return web.Fail(err)
		}
		for _, row := range rows {
			summaries[row.CampaignID] = finalizeSummary(Summary{
				TotalPosts:     row.TotalPosts,
				PublishedCount: row.PublishedCount,
				ScheduledCount: row.ScheduledCount,
				DraftCount:     row.DraftCount,
				FailedCount:    row.FailedCount,
				Views:          row.Views,
				Likes:          row.Likes,
				Replies:        row.Replies,
				Reposts:        row.Reposts,
				Quotes:         row.Quotes,
				Shares:         row.Shares,
			})
		}
	}

	out := make([]CampaignView, 0, len(list))
	for _, c := range list {
		out = append(out, presentCampaign(c, summaries[c.ID]))
	}
	return web.JSON(map[string]any{"data": out})
}

func loadCampaignPosts(ctx context.Context, userID, campaignID int64, onlyPublished bool) ([]posts.View, error) {
	q := model.Query[models.Post]().
		WhereEq("user_id", userID).
		WhereRaw("exists (select 1 from campaign_posts cp where cp.post_id = posts.id and cp.campaign_id = ?)", campaignID).
		WithWhere("items", func(b *model.Builder[models.PostItem]) *model.Builder[models.PostItem] {
			return b.OrderBy("position")
		})
	if onlyPublished {
		q = q.WhereEq("status", models.StatusPublished)
	}
	list, err := q.OrderByRaw("case when status = 'published' then 0 when status = 'scheduled' then 1 else 2 end asc, coalesce(published_at, scheduled_at, updated_at) desc, id desc").Get(ctx)
	if err != nil {
		return nil, err
	}
	return posts.PresentForUser(ctx, userID, list)
}

func findOwnerCampaign(r *web.Request) (models.Campaign, error) {
	return model.Query[models.Campaign]().WhereEq("user_id", models.OwnerID(r)).Find(r, r.PathValue("campaign"))
}

func Store(r *web.Request) *web.Response {
	in, err := r.Bind[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if errs := in.check(false); len(errs) > 0 {
		return web.InvalidErrors(errs)
	}

	var pinHash *string
	if in.Pin != nil && strings.TrimSpace(*in.Pin) != "" {
		pinHash, err = hashPin(strings.TrimSpace(*in.Pin))
		if err != nil {
			return web.Fail(err)
		}
	}

	tok := newToken()
	shareEnabled := false
	if in.ShareEnabled != nil {
		shareEnabled = *in.ShareEnabled
	}
	shareDrafts := false
	if in.ShareIncludeDrafts != nil {
		shareDrafts = *in.ShareIncludeDrafts
	}

	var targetViews int64
	if in.TargetViews != nil && *in.TargetViews > 0 {
		targetViews = *in.TargetViews
	}
	var targetPosts int
	if in.TargetPosts != nil && *in.TargetPosts > 0 {
		targetPosts = *in.TargetPosts
	}

	ownerID := models.OwnerID(r)
	c, err := db.TransactionValue(r, func(ctx context.Context) (models.Campaign, error) {
		c := models.Campaign{
			UserID:             ownerID,
			Name:               in.Name,
			ClientName:         in.ClientName,
			Description:        in.Description,
			ShareToken:         &tok,
			ShareEnabled:       shareEnabled,
			ShareIncludeDrafts: shareDrafts,
			SharePinHash:       pinHash,
			TargetViews:        targetViews,
			TargetPosts:        targetPosts,
		}
		if err := model.Create(ctx, &c); err != nil {
			return c, err
		}
		if len(in.PostIDs) > 0 {
			if err := attachPosts(ctx, ownerID, c.ID, in.PostIDs); err != nil {
				return c, err
			}
		}
		return c, nil
	})
	if err != nil {
		return web.Fail(err)
	}

	postViews, err := loadCampaignPosts(r, ownerID, c.ID, false)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"campaign": presentCampaign(c, summarizeViews(postViews)),
		"posts":    postViews,
	}).WithStatus(201)
}

func Show(r *web.Request) *web.Response {
	c, err := findOwnerCampaign(r)
	if err != nil {
		return web.Fail(err)
	}
	postViews, err := loadCampaignPosts(r, c.UserID, c.ID, false)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"campaign": presentCampaign(c, summarizeViews(postViews)),
		"posts":    postViews,
	})
}

func Update(r *web.Request) *web.Response {
	c, err := findOwnerCampaign(r)
	if err != nil {
		return web.Fail(err)
	}
	in, err := r.Bind[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if errs := in.check(true); len(errs) > 0 {
		return web.InvalidErrors(errs)
	}

	vals := db.Values{}
	if in.Name != "" {
		vals["name"] = in.Name
	}
	vals["client_name"] = in.ClientName
	vals["description"] = in.Description
	if in.ShareEnabled != nil {
		vals["share_enabled"] = *in.ShareEnabled
	}
	if in.ShareIncludeDrafts != nil {
		vals["share_include_drafts"] = *in.ShareIncludeDrafts
	}
	if in.ClearPin {
		vals["share_pin_hash"] = nil
	} else if in.Pin != nil && strings.TrimSpace(*in.Pin) != "" {
		h, err := hashPin(strings.TrimSpace(*in.Pin))
		if err != nil {
			return web.Fail(err)
		}
		vals["share_pin_hash"] = *h
	}
	if in.RegenerateToken || c.ShareToken == nil || *c.ShareToken == "" {
		tok := newToken()
		vals["share_token"] = tok
	}
	if in.TargetViews != nil {
		tv := *in.TargetViews
		if tv < 0 {
			tv = 0
		}
		vals["target_views"] = tv
	}
	if in.TargetPosts != nil {
		tp := *in.TargetPosts
		if tp < 0 {
			tp = 0
		}
		vals["target_posts"] = tp
	}

	if err := model.Update(r, &c, vals); err != nil {
		return web.Fail(err)
	}
	fresh, err := findOwnerCampaign(r)
	if err != nil {
		return web.Fail(err)
	}
	postViews, err := loadCampaignPosts(r, fresh.UserID, fresh.ID, false)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"campaign": presentCampaign(fresh, summarizeViews(postViews)),
		"posts":    postViews,
	})
}

func Destroy(r *web.Request) *web.Response {
	c, err := findOwnerCampaign(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &c); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

type PostIDsInput struct {
	PostIDs []int64 `json:"post_ids"`
}

func attachPosts(ctx context.Context, userID, campaignID int64, postIDs []int64) error {
	if len(postIDs) == 0 {
		return nil
	}
	validIDs, err := model.Query[models.Post]().WhereEq("user_id", userID).WhereIn("id", postIDs).Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	if len(validIDs) == 0 {
		return nil
	}
	existingIDs, err := model.Query[models.CampaignPost]().WhereEq("campaign_id", campaignID).WhereIn("post_id", validIDs).Pluck[int64](ctx, "post_id")
	if err != nil {
		return err
	}
	existing := map[int64]bool{}
	for _, id := range existingIDs {
		existing[id] = true
	}
	for _, pid := range validIDs {
		if existing[pid] {
			continue
		}
		existing[pid] = true
		cp := models.CampaignPost{CampaignID: campaignID, PostID: pid}
		if err := model.Create(ctx, &cp); err != nil {
			return err
		}
	}
	return nil
}

func AttachPosts(r *web.Request) *web.Response {
	c, err := findOwnerCampaign(r)
	if err != nil {
		return web.Fail(err)
	}
	in, err := r.Bind[PostIDsInput]()
	if err != nil {
		return web.Fail(err)
	}
	if len(in.PostIDs) == 0 {
		return web.Invalid("post_ids", "Pilih minimal 1 utas.")
	}
	if err := attachPosts(r, c.UserID, c.ID, in.PostIDs); err != nil {
		return web.Fail(err)
	}
	postViews, err := loadCampaignPosts(r, c.UserID, c.ID, false)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"campaign": presentCampaign(c, summarizeViews(postViews)),
		"posts":    postViews,
	})
}

func DetachPost(r *web.Request) *web.Response {
	c, err := findOwnerCampaign(r)
	if err != nil {
		return web.Fail(err)
	}
	postID := r.PathValue("post")
	if _, err := model.Query[models.CampaignPost]().WhereEq("campaign_id", c.ID).WhereEq("post_id", postID).Delete(r); err != nil {
		return web.Fail(err)
	}
	postViews, err := loadCampaignPosts(r, c.UserID, c.ID, false)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"campaign": presentCampaign(c, summarizeViews(postViews)),
		"posts":    postViews,
	})
}

func Export(r *web.Request) *web.Response {
	c, err := findOwnerCampaign(r)
	if err != nil {
		return web.Fail(err)
	}
	setting, err := loadSettingForUser(r, c.UserID)
	if err != nil {
		return web.Fail(err)
	}
	postViews, err := loadCampaignPosts(r, c.UserID, c.ID, false)
	if err != nil {
		return web.Fail(err)
	}
	return buildCSVResponse(c, setting, postViews)
}

func ExportPDF(r *web.Request) *web.Response {
	c, err := findOwnerCampaign(r)
	if err != nil {
		return web.Fail(err)
	}
	setting, err := loadSettingForUser(r, c.UserID)
	if err != nil {
		return web.Fail(err)
	}
	postViews, err := loadCampaignPosts(r, c.UserID, c.ID, false)
	if err != nil {
		return web.Fail(err)
	}
	return buildPDFResponse(r, c, setting, postViews, false)
}

func loadSettingForUser(ctx context.Context, userID int64) (models.Setting, error) {
	s, err := model.Query[models.Setting]().WhereEq("user_id", userID).First(ctx)
	if err != nil {
		return models.Setting{Timezone: "Asia/Jakarta"}, nil
	}
	return s, nil
}

func verifyPublicCampaign(r *web.Request) (models.Campaign, *web.Response) {
	token := strings.TrimSpace(r.PathValue("token"))
	if token == "" {
		return models.Campaign{}, web.JSON(map[string]string{"message": "Laporan campaign tidak ditemukan."}).WithStatus(http.StatusNotFound)
	}
	c, err := model.Query[models.Campaign]().WhereEq("share_token", token).First(r)
	if err != nil || !c.ShareEnabled {
		return models.Campaign{}, web.JSON(map[string]string{"message": "Laporan campaign tidak ditemukan atau tautan sedang dinonaktifkan."}).WithStatus(http.StatusNotFound)
	}
	if c.SharePinHash != nil && *c.SharePinHash != "" {
		pin := strings.TrimSpace(r.Header.Get("X-Campaign-Pin"))
		if pin == "" {
			pin = strings.TrimSpace(r.URL.Query().Get("pin"))
		}
		if pin == "" {
			return models.Campaign{}, web.JSON(map[string]any{
				"locked": true,
				"campaign": map[string]any{
					"name":        c.Name,
					"client_name": c.ClientName,
				},
			})
		}
		if bcrypt.CompareHashAndPassword([]byte(*c.SharePinHash), []byte(pin)) != nil {
			return models.Campaign{}, web.JSON(map[string]any{
				"locked":  true,
				"message": "PIN akses salah.",
				"campaign": map[string]any{
					"name":        c.Name,
					"client_name": c.ClientName,
				},
			}).WithStatus(http.StatusForbidden)
		}
	}
	return c, nil
}

func PublicShow(r *web.Request) *web.Response {
	c, failResp := verifyPublicCampaign(r)
	if failResp != nil {
		return failResp
	}
	setting, err := loadSettingForUser(r, c.UserID)
	if err != nil {
		return web.Fail(err)
	}
	postViews, err := loadCampaignPosts(r, c.UserID, c.ID, !c.ShareIncludeDrafts)
	if err != nil {
		return web.Fail(err)
	}
	go func(parent context.Context, userID, campaignID int64) {
		bgCtx, cancel := context.WithTimeout(context.WithoutCancel(parent), 20*time.Second)
		defer cancel()
		posts.SyncCampaignIfStale(bgCtx, userID, campaignID)
	}(r, c.UserID, c.ID)
	summary := summarizeViews(postViews)
	return web.JSON(map[string]any{
		"locked": false,
		"campaign": map[string]any{
			"name":                 c.Name,
			"client_name":          c.ClientName,
			"description":          c.Description,
			"share_include_drafts": c.ShareIncludeDrafts,
			"target_views":         c.TargetViews,
			"target_posts":         c.TargetPosts,
			"summary":              summary,
			"updated_at":           c.UpdatedAt,
		},
		"account": map[string]any{
			"username":            nullIfEmpty(setting.ThreadsUsername),
			"profile_picture_url": nullIfEmpty(setting.ThreadsPicture),
			"followers_count":     setting.FollowersCount,
			"timezone":            setting.Location().String(),
			"insights_refreshed_at": setting.InsightsRefreshedAt,
		},
		"posts": postViews,
	})
}

func PublicExport(r *web.Request) *web.Response {
	c, failResp := verifyPublicCampaign(r)
	if failResp != nil {
		return failResp
	}
	setting, err := loadSettingForUser(r, c.UserID)
	if err != nil {
		return web.Fail(err)
	}
	postViews, err := loadCampaignPosts(r, c.UserID, c.ID, !c.ShareIncludeDrafts)
	if err != nil {
		return web.Fail(err)
	}
	return buildCSVResponse(c, setting, postViews)
}

func PublicExportPDF(r *web.Request) *web.Response {
	c, failResp := verifyPublicCampaign(r)
	if failResp != nil {
		return failResp
	}
	setting, err := loadSettingForUser(r, c.UserID)
	if err != nil {
		return web.Fail(err)
	}
	postViews, err := loadCampaignPosts(r, c.UserID, c.ID, !c.ShareIncludeDrafts)
	if err != nil {
		return web.Fail(err)
	}
	return buildPDFResponse(r, c, setting, postViews, true)
}

func buildPDFResponse(r *web.Request, c models.Campaign, setting models.Setting, list []posts.View, isPublic bool) *web.Response {
	sum := summarizeViews(list)
	var shareURL string
	if c.ShareEnabled && c.ShareToken != nil && *c.ShareToken != "" {
		appURL := strings.TrimRight(services.From(r).AppURL, "/")
		if appURL != "" {
			shareURL = appURL + "/share/" + *c.ShareToken
		}
	}
	data, err := pdfdoc.BuildCampaignReportPDF(r, pdfdoc.CampaignReportInput{
		Campaign: c,
		Summary: pdfdoc.CampaignSummary{
			TotalPosts:     sum.TotalPosts,
			PublishedCount: sum.PublishedCount,
			ScheduledCount: sum.ScheduledCount,
			DraftCount:     sum.DraftCount,
			FailedCount:    sum.FailedCount,
			Views:          sum.Views,
			Likes:          sum.Likes,
			Replies:        sum.Replies,
			Reposts:        sum.Reposts,
			Quotes:         sum.Quotes,
			Shares:         sum.Shares,
			EngagementRate: sum.EngagementRate,
			AvgViews:       sum.AvgViews,
		},
		Posts:         list,
		Username:      setting.ThreadsUsername,
		Followers:     setting.FollowersCount,
		Timezone:      setting.Location().String(),
		RefreshedAt:   setting.InsightsRefreshedAt,
		ShareURL:      shareURL,
		IncludeDrafts: !isPublic || c.ShareIncludeDrafts,
	}, time.Now())
	if err != nil {
		return web.Fail(err)
	}
	safeName := safeReportFilename(c.Name, c.ID)
	return web.Text(string(data)).
		WithHeader("Content-Type", "application/pdf").
		WithHeader("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-report.pdf"`, safeName))
}

func safeReportFilename(name string, id int64) string {
	safeName := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		if r == ' ' {
			return '-'
		}
		return -1
	}, strings.ToLower(name))
	if safeName == "" {
		safeName = fmt.Sprintf("campaign-%d", id)
	}
	return safeName
}

func nullIfEmpty(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return &s
}

func buildCSVResponse(c models.Campaign, setting models.Setting, list []posts.View) *web.Response {
	loc := setting.Location()
	var buf strings.Builder
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{
		"Campaign", "Brand/Client", "Judul Utas", "Status", "Tanggal Tayang/Jadwal",
		"Jumlah Slide", "Views", "Likes", "Replies", "Reposts", "Quotes", "Shares", "Permalink", "Isi Utas",
	})
	for _, p := range list {
		var when string
		if p.PublishedAt != nil {
			when = p.PublishedAt.In(loc).Format("2006-01-02 15:04")
		} else if p.ScheduledAt != nil {
			when = p.ScheduledAt.In(loc).Format("2006-01-02 15:04")
		}
		var views, likes, replies, reposts, quotes, shares int64
		if p.Metrics != nil {
			views = p.Metrics.Views
			likes = p.Metrics.Likes
			replies = p.Metrics.Replies
			reposts = p.Metrics.Reposts
			quotes = p.Metrics.Quotes
			shares = p.Metrics.Shares
		}
		var link string
		if p.Permalink != nil {
			link = *p.Permalink
		}
		var texts []string
		for _, it := range p.Items {
			if it.Text != "" {
				texts = append(texts, it.Text)
			}
		}
		title := p.Title
		if title == "" && len(p.Items) > 0 {
			title = p.Items[0].Text
			if utf8.RuneCountInString(title) > 80 {
				title = string([]rune(title)[:80]) + "..."
			}
		}
		_ = w.Write([]string{
			c.Name,
			c.ClientName,
			title,
			p.Status,
			when,
			fmt.Sprintf("%d", len(p.Items)),
			fmt.Sprintf("%d", views),
			fmt.Sprintf("%d", likes),
			fmt.Sprintf("%d", replies),
			fmt.Sprintf("%d", reposts),
			fmt.Sprintf("%d", quotes),
			fmt.Sprintf("%d", shares),
			link,
			strings.Join(texts, "\n---\n"),
		})
	}
	w.Flush()

	safeName := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		if r == ' ' {
			return '-'
		}
		return -1
	}, strings.ToLower(c.Name))
	if safeName == "" {
		safeName = fmt.Sprintf("campaign-%d", c.ID)
	}
	return web.Text(buf.String()).
		WithHeader("Content-Type", "text/csv; charset=utf-8").
		WithHeader("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-report.csv"`, safeName))
}
