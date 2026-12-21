package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"app/models"
	"app/services"
)

var ErrNotConfigured = errors.New("API key OpenAI belum diisi di Pengaturan.")

type Client struct {
	BaseURL string
	Key     string
	Model   string
	Image   string
	Style   string
}

func FromSettings(ctx context.Context) (Client, error) {
	s, err := models.LoadSetting(ctx)
	if err != nil {
		return Client{}, err
	}
	svc := services.From(ctx)
	c := Client{BaseURL: svc.OpenAIBaseURL, Key: s.OpenAIKeyValue(), Model: s.OpenAIModel, Image: svc.ImageModel, Style: s.WritingStyle}
	if c.Model == "" {
		c.Model = svc.OpenAIModel
	}
	if c.Key == "" {
		return c, ErrNotConfigured
	}
	return c, nil
}

type Image struct {
	Mime string
	Data []byte
}

type part struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *imageURL `json:"image_url,omitempty"`
}

type imageURL struct {
	URL string `json:"url"`
}

type message struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

// complete asks for a JSON object matching schema and decodes it into out.
func (c Client) complete(ctx context.Context, system, user string, images []Image, name string, schema map[string]any, out any) error {
	content := []part{{Type: "text", Text: user}}
	for _, img := range images {
		content = append(content, part{Type: "image_url", ImageURL: &imageURL{URL: "data:" + img.Mime + ";base64," + base64.StdEncoding.EncodeToString(img.Data)}})
	}
	body, err := json.Marshal(map[string]any{
		"model":    c.Model,
		"messages": []message{{Role: "system", Content: system}, {Role: "user", Content: content}},
		"response_format": map[string]any{
			"type":        "json_schema",
			"json_schema": map[string]any{"name": name, "strict": true, "schema": schema},
		},
	})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 150*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("OpenAI tidak bisa dihubungi: %w", err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return err
	}
	var payload struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
				Refusal string `json:"refusal"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return fmt.Errorf("OpenAI: respons tidak terbaca (%s)", res.Status)
	}
	if payload.Error != nil {
		return errors.New("OpenAI: " + payload.Error.Message)
	}
	if len(payload.Choices) == 0 {
		return errors.New("OpenAI: respons kosong")
	}
	msg := payload.Choices[0].Message
	if msg.Refusal != "" {
		return errors.New("OpenAI menolak: " + msg.Refusal)
	}
	return json.Unmarshal([]byte(msg.Content), out)
}

func (c Client) system() string {
	style := strings.TrimSpace(c.Style)
	if style == "" {
		return rules
	}
	return rules + "\n\nExtra rules from the account owner (they win over the rules above):\n" + style
}

func object(props map[string]any) map[string]any {
	required := make([]string, 0, len(props))
	for k := range props {
		required = append(required, k)
	}
	return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
}

var str = map[string]any{"type": "string"}

type ThreadItem struct {
	Text      string `json:"text"`
	ImageHint string `json:"image_hint"`
}

type Thread struct {
	Title    string       `json:"title"`
	TopicTag string       `json:"topic_tag"`
	Items    []ThreadItem `json:"items"`
	Hooks    []string     `json:"hooks"`
}

func (c Client) Thread(ctx context.Context, brief, facts string, count int, images []Image) (Thread, error) {
	user := fmt.Sprintf("Write a Threads thread of exactly %d posts.\n\nWhat it is about (owner's words):\n%s\n\nFacts you may use (use nothing else):\n%s\n\n", count, brief, facts)
	if len(images) > 0 {
		user += "Screenshots are attached. Read numbers and labels from them as extra facts, and say in image_hint which screenshot fits which post and what to mark or zoom.\n"
	}
	user += "Also give 3 alternative first posts (hooks) with different angles, each under 500 characters, and a short Indonesian title for the owner's list (not posted). topic_tag: one short Threads topic (1-3 words) or empty."
	schema := object(map[string]any{
		"title":     str,
		"topic_tag": str,
		"items":     map[string]any{"type": "array", "items": object(map[string]any{"text": str, "image_hint": str})},
		"hooks":     map[string]any{"type": "array", "items": str},
	})
	var out Thread
	err := c.complete(ctx, c.system(), user, images, "thread", schema, &out)
	for i := range out.Items {
		out.Items[i].Text = Clean(out.Items[i].Text)
	}
	for i := range out.Hooks {
		out.Hooks[i] = Clean(out.Hooks[i])
	}
	return out, err
}

func (c Client) Rewrite(ctx context.Context, text, instruction string) (string, error) {
	if strings.TrimSpace(instruction) == "" {
		instruction = "Make it sound more natural and human. Keep every fact."
	}
	user := "Rewrite this single Threads post. Instruction: " + instruction + "\n\nPost:\n" + text
	var out struct {
		Text string `json:"text"`
	}
	err := c.complete(ctx, c.system(), user, nil, "rewrite", object(map[string]any{"text": str}), &out)
	return Clean(out.Text), err
}

type Overlay struct {
	Big   string `json:"big"`
	Line1 string `json:"line1"`
	Line2 string `json:"line2"`
}

func (c Client) Overlay(ctx context.Context, brief, focus string, images []Image) (Overlay, error) {
	user := "Write the text overlay for a 1:1 image: a phone screenshot on the left with one marked detail, the detail zoomed on the right, and text under the zoom.\n" +
		"big: the key number or 1-2 words from the screenshot (max 8 characters if possible, e.g. \"4,3 W\", \"84 ms\", \"11 hari\").\n" +
		"line1: what it means, max 2 short lines separated by \\n, max 18 characters per line.\n" +
		"line2: small context, max 2 short lines separated by \\n, max 24 characters per line.\n\n" +
		"Thread topic: " + brief + "\nWhat is marked: " + focus
	var out Overlay
	err := c.complete(ctx, c.system(), user, images, "overlay", object(map[string]any{"big": str, "line1": str, "line2": str}), &out)
	out.Big, out.Line1, out.Line2 = Clean(out.Big), Clean(out.Line1), Clean(out.Line2)
	return out, err
}

func (c Client) Ping(ctx context.Context) error {
	var out struct {
		OK string `json:"ok"`
	}
	return c.complete(ctx, "Reply with JSON only.", `Return {"ok":"yes"}.`, nil, "ping", object(map[string]any{"ok": str}), &out)
}

// Clean removes the dashes the writing rules forbid, in case the model slips.
func Clean(s string) string {
	s = strings.ReplaceAll(s, " — ", ", ")
	s = strings.ReplaceAll(s, "—", ", ")
	s = strings.ReplaceAll(s, " – ", " - ")
	s = strings.ReplaceAll(s, "–", "-")
	return strings.TrimSpace(s)
}

type Idea struct {
	Hook  string `json:"hook"`
	Angle string `json:"angle"`
}

// Ideas brainstorms opening posts for a topic. The angle is a short note for the owner, not posted.
func (c Client) Ideas(ctx context.Context, topic, facts string, count int) ([]Idea, error) {
	user := fmt.Sprintf("Brainstorm %d different opening posts (hooks) for a Threads thread.\n\nTopic (owner's words):\n%s\n\nFacts you may use (use nothing else, never invent numbers):\n%s\n\n"+
		"Each hook stands alone, is under 280 characters and takes a different angle: a personal moment, a surprising number from the facts, a mistake, a question, a before/after. "+
		"angle: 2-5 Indonesian words naming the angle.", count, topic, facts)
	schema := object(map[string]any{"ideas": map[string]any{"type": "array", "items": object(map[string]any{"hook": str, "angle": str})}})
	var out struct {
		Ideas []Idea `json:"ideas"`
	}
	err := c.complete(ctx, c.system(), user, nil, "ideas", schema, &out)
	for i := range out.Ideas {
		out.Ideas[i].Hook = Clean(out.Ideas[i].Hook)
	}
	return out.Ideas, err
}

// SuggestReply drafts an answer to a reader's reply, in the owner's voice.
func (c Client) SuggestReply(ctx context.Context, post, reply, username string) ([]string, error) {
	user := "Someone replied to the owner's Threads post. Write 3 short, different answers the owner could post back (each under 200 characters): warm, specific to what they said, no sales talk, no generic thanks-only replies. If they asked a question, answer it only with what the post says; if the post does not say, the answer may admit it or ask back.\n\n" +
		"Owner's post:\n" + post + "\n\nReply from @" + username + ":\n" + reply
	var out struct {
		Answers []string `json:"answers"`
	}
	err := c.complete(ctx, c.system(), user, nil, "reply", object(map[string]any{"answers": map[string]any{"type": "array", "items": str}}), &out)
	for i := range out.Answers {
		out.Answers[i] = Clean(out.Answers[i])
	}
	return out.Answers, err
}

// Remix rewrites an existing high-performing thread from a fresh angle while keeping all real facts intact.
func (c Client) Remix(ctx context.Context, original string, count int, angle string) (Thread, error) {
	if strings.TrimSpace(angle) == "" {
		angle = "a fresh opening hook and clearer structure for new readers"
	}
	user := fmt.Sprintf("Remix this past Threads thread into a fresh %d-post thread with %s.\nKeep only facts that appear in the original thread; never invent new numbers or claims.\n\nOriginal thread:\n%s\n\nAlso give 3 alternative opening hooks under 500 characters and a short Indonesian title. topic_tag: 1-3 words or empty.", count, angle, original)
	schema := object(map[string]any{
		"title":     str,
		"topic_tag": str,
		"items":     map[string]any{"type": "array", "items": object(map[string]any{"text": str, "image_hint": str})},
		"hooks":     map[string]any{"type": "array", "items": str},
	})
	var out Thread
	err := c.complete(ctx, c.system(), user, nil, "remix", schema, &out)
	for i := range out.Items {
		out.Items[i].Text = Clean(out.Items[i].Text)
	}
	for i := range out.Hooks {
		out.Hooks[i] = Clean(out.Hooks[i])
	}
	return out, err
}
