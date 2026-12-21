package threads

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"app/models"
)

// Graph is a variable so tests can point it at a fake server.
var Graph = "https://graph.threads.net"

var ErrNotConnected = errors.New("Akun Threads belum terhubung. Isi token di Pengaturan.")

type Client struct {
	Token  string
	UserID string
	http   *http.Client
}

type Profile struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Picture  string `json:"threads_profile_picture_url"`
}

type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string { return "Threads: " + e.Message }

func NewClient(token string) Client {
	return Client{Token: token, http: &http.Client{Timeout: 60 * time.Second}}
}

// FromSettings builds a client for the workspace owner's connected account.
func FromSettings(ctx context.Context) (Client, models.Setting, error) {
	s, err := models.LoadSetting(ctx)
	if err != nil {
		return Client{}, s, err
	}
	token := s.ThreadsTokenValue()
	if token == "" {
		return Client{}, s, ErrNotConnected
	}
	c := NewClient(token)
	c.UserID = s.ThreadsUserID
	if c.UserID == "" {
		c.UserID = "me"
	}
	return c, s, nil
}

func (c Client) do(ctx context.Context, method, path string, params url.Values, out any) error {
	if params == nil {
		params = url.Values{}
	}
	params.Set("access_token", c.Token)
	endpoint := Graph + path
	var body io.Reader
	if method == http.MethodGet {
		endpoint += "?" + params.Encode()
	} else {
		body = strings.NewReader(params.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("Threads tidak bisa dihubungi: %w", err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return err
	}
	if res.StatusCode >= 400 {
		var payload struct {
			Error struct {
				Message     string `json:"message"`
				UserMessage string `json:"error_user_msg"`
			} `json:"error"`
		}
		_ = json.Unmarshal(data, &payload)
		msg := payload.Error.UserMessage
		if msg == "" {
			msg = payload.Error.Message
		}
		if msg == "" {
			msg = res.Status
		}
		return &APIError{Status: res.StatusCode, Message: msg}
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(data, out)
}

func (c Client) Me(ctx context.Context) (Profile, error) {
	var p Profile
	err := c.do(ctx, http.MethodGet, "/v1.0/me", url.Values{"fields": {"id,username,name,threads_profile_picture_url"}}, &p)
	return p, err
}

// Refresh exchanges a long-lived token for a new one valid for another 60 days.
func (c Client) Refresh(ctx context.Context) (string, time.Time, error) {
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	err := c.do(ctx, http.MethodGet, "/refresh_access_token", url.Values{"grant_type": {"th_refresh_token"}}, &out)
	if err != nil {
		return "", time.Time{}, err
	}
	return out.AccessToken, time.Now().UTC().Add(time.Duration(out.ExpiresIn) * time.Second), nil
}

func (c Client) createContainer(ctx context.Context, params url.Values) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	if err := c.do(ctx, http.MethodPost, "/v1.0/"+c.UserID+"/threads", params, &out); err != nil {
		return "", err
	}
	return out.ID, nil
}

// waitReady polls a container until Threads has fetched and processed its media.
func (c Client) waitReady(ctx context.Context, id string) error {
	deadline := time.Now().Add(90 * time.Second)
	for {
		var out struct {
			Status       string `json:"status"`
			ErrorMessage string `json:"error_message"`
		}
		if err := c.do(ctx, http.MethodGet, "/v1.0/"+id, url.Values{"fields": {"status,error_message"}}, &out); err != nil {
			return err
		}
		switch out.Status {
		case "FINISHED", "PUBLISHED", "":
			return nil
		case "ERROR", "EXPIRED":
			msg := out.ErrorMessage
			if msg == "" {
				msg = "media ditolak Threads"
			}
			return &APIError{Message: msg}
		}
		if time.Now().After(deadline) {
			return &APIError{Message: "media belum selesai diproses Threads"}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(3 * time.Second):
		}
	}
}

func (c Client) publish(ctx context.Context, creationID string) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	err := c.do(ctx, http.MethodPost, "/v1.0/"+c.UserID+"/threads_publish", url.Values{"creation_id": {creationID}}, &out)
	return out.ID, err
}

func (c Client) Permalink(ctx context.Context, id string) (string, error) {
	var out struct {
		Permalink string `json:"permalink"`
	}
	err := c.do(ctx, http.MethodGet, "/v1.0/"+id, url.Values{"fields": {"permalink"}}, &out)
	return out.Permalink, err
}

type Post struct {
	Text         string
	ImageURLs    []string
	TopicTag     string
	ReplyTo      string
	ReplyControl string
}

// Create publishes one post (text, image or carousel) and returns its Threads media id.
func (c Client) Create(ctx context.Context, p Post) (string, error) {
	params := url.Values{}
	if p.Text != "" {
		params.Set("text", p.Text)
	}
	if p.ReplyTo != "" {
		params.Set("reply_to_id", p.ReplyTo)
	}
	if p.TopicTag != "" {
		params.Set("topic_tag", p.TopicTag)
	}
	if p.ReplyControl != "" {
		params.Set("reply_control", p.ReplyControl)
	}

	switch len(p.ImageURLs) {
	case 0:
		params.Set("media_type", "TEXT")
	case 1:
		params.Set("media_type", "IMAGE")
		params.Set("image_url", p.ImageURLs[0])
	default:
		children := make([]string, 0, len(p.ImageURLs))
		for _, u := range p.ImageURLs {
			id, err := c.createContainer(ctx, url.Values{"media_type": {"IMAGE"}, "image_url": {u}, "is_carousel_item": {"true"}})
			if err != nil {
				return "", err
			}
			children = append(children, id)
		}
		for _, id := range children {
			if err := c.waitReady(ctx, id); err != nil {
				return "", err
			}
		}
		params.Set("media_type", "CAROUSEL")
		params.Set("children", strings.Join(children, ","))
	}

	container, err := c.createContainer(ctx, params)
	if err != nil {
		return "", err
	}
	if err := c.waitReady(ctx, container); err != nil {
		return "", err
	}
	return c.publish(ctx, container)
}

type Metrics struct {
	Views, Likes, Replies, Reposts, Quotes, Shares int64
}

type insightRow struct {
	Name   string `json:"name"`
	Values []struct {
		Value   int64  `json:"value"`
		EndTime string `json:"end_time"`
	} `json:"values"`
	TotalValue *struct {
		Value int64 `json:"value"`
	} `json:"total_value"`
}

func (r insightRow) total() int64 {
	if r.TotalValue != nil {
		return r.TotalValue.Value
	}
	var sum int64
	for _, v := range r.Values {
		sum += v.Value
	}
	return sum
}

func (c Client) MediaMetrics(ctx context.Context, id string) (Metrics, error) {
	var out struct {
		Data []insightRow `json:"data"`
	}
	err := c.do(ctx, http.MethodGet, "/v1.0/"+id+"/insights", url.Values{"metric": {"views,likes,replies,reposts,quotes,shares"}}, &out)
	if err != nil {
		return Metrics{}, err
	}
	var m Metrics
	for _, row := range out.Data {
		switch row.Name {
		case "views":
			m.Views = row.total()
		case "likes":
			m.Likes = row.total()
		case "replies":
			m.Replies = row.total()
		case "reposts":
			m.Reposts = row.total()
		case "quotes":
			m.Quotes = row.total()
		case "shares":
			m.Shares = row.total()
		}
	}
	return m, nil
}

// DailyViews returns account views per day (keyed by the end_time date Threads reports) between since and until.
func (c Client) DailyViews(ctx context.Context, since, until time.Time) (map[string]int64, error) {
	var out struct {
		Data []insightRow `json:"data"`
	}
	params := url.Values{
		"metric": {"views"},
		"since":  {strconv.FormatInt(since.Unix(), 10)},
		"until":  {strconv.FormatInt(until.Unix(), 10)},
	}
	if err := c.do(ctx, http.MethodGet, "/v1.0/"+c.UserID+"/threads_insights", params, &out); err != nil {
		return nil, err
	}
	days := map[string]int64{}
	for _, row := range out.Data {
		if row.Name != "views" {
			continue
		}
		for _, v := range row.Values {
			t, err := time.Parse("2006-01-02T15:04:05-0700", v.EndTime)
			if err != nil {
				continue
			}
			// end_time marks the end of the day the value covers.
			days[t.Add(-time.Hour).Format("2006-01-02")] += v.Value
		}
	}
	return days, nil
}

func (c Client) Followers(ctx context.Context) (int64, error) {
	var out struct {
		Data []insightRow `json:"data"`
	}
	if err := c.do(ctx, http.MethodGet, "/v1.0/"+c.UserID+"/threads_insights", url.Values{"metric": {"followers_count"}}, &out); err != nil {
		return 0, err
	}
	for _, row := range out.Data {
		if row.Name == "followers_count" {
			return row.total(), nil
		}
	}
	return 0, nil
}

type Reply struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	Username  string `json:"username"`
	Timestamp string `json:"timestamp"`
	Permalink string `json:"permalink"`
	RepliedTo struct {
		ID string `json:"id"`
	} `json:"replied_to"`
}

// Conversation lists every reply under a post, nested ones included, so answers made in the Threads app show up too.
// It needs the threads_read_replies permission.
func (c Client) Conversation(ctx context.Context, mediaID string) ([]Reply, error) {
	var all []Reply
	after := ""
	for page := 0; page < 4; page++ {
		params := url.Values{"fields": {"id,text,username,timestamp,permalink,replied_to"}, "limit": {"100"}}
		if after != "" {
			params.Set("after", after)
		}
		var out struct {
			Data   []Reply `json:"data"`
			Paging struct {
				Cursors struct {
					After string `json:"after"`
				} `json:"cursors"`
				Next string `json:"next"`
			} `json:"paging"`
		}
		if err := c.do(ctx, http.MethodGet, "/v1.0/"+mediaID+"/conversation", params, &out); err != nil {
			return all, err
		}
		all = append(all, out.Data...)
		if out.Paging.Next == "" || out.Paging.Cursors.After == "" || len(out.Data) == 0 {
			break
		}
		after = out.Paging.Cursors.After
	}
	return all, nil
}

type ThreadPost struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	Timestamp string `json:"timestamp"`
	Permalink string `json:"permalink"`
	MediaType string `json:"media_type"`
}

// Threads lists the account's own top-level posts published since the given time, newest first.
func (c Client) Threads(ctx context.Context, since time.Time, max int) ([]ThreadPost, error) {
	var all []ThreadPost
	after := ""
	for len(all) < max {
		params := url.Values{
			"fields": {"id,text,timestamp,permalink,media_type"},
			"since":  {strconv.FormatInt(since.Unix(), 10)},
			"limit":  {"50"},
		}
		if after != "" {
			params.Set("after", after)
		}
		var page struct {
			Data   []ThreadPost `json:"data"`
			Paging struct {
				Cursors struct {
					After string `json:"after"`
				} `json:"cursors"`
				Next string `json:"next"`
			} `json:"paging"`
		}
		if err := c.do(ctx, http.MethodGet, "/v1.0/"+c.UserID+"/threads", params, &page); err != nil {
			return all, err
		}
		all = append(all, page.Data...)
		if page.Paging.Next == "" || page.Paging.Cursors.After == "" || len(page.Data) == 0 {
			break
		}
		after = page.Paging.Cursors.After
	}
	if len(all) > max {
		all = all[:max]
	}
	return all, nil
}
