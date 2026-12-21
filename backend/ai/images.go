package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"time"
)

var Sizes = map[string]string{"square": "1024x1024", "portrait": "1024x1536", "landscape": "1536x1024"}

// PicturePrompt turns a post and its image hint into instructions for the image model.
// With sources the model edits the owner's photos, so their numbers and labels must survive untouched.
func PicturePrompt(text, hint, instruction string, edit bool) string {
	var b strings.Builder
	if edit {
		b.WriteString("Turn the attached photo or screenshot into one clean image for a Threads post. ")
		b.WriteString("Keep every number, label and piece of UI text exactly as it appears; never invent, change or translate data. ")
		b.WriteString("You may crop, zoom into the relevant detail, mark it with a simple highlight, fix lighting and place it on a calm background.\n")
	} else {
		b.WriteString("Create one image for a Threads post. It should look like a real, candid photo someone took themselves, not a stock photo or an ad. ")
		b.WriteString("No text, numbers, logos or watermarks in the image unless the instruction asks for them.\n")
	}
	if hint = strings.TrimSpace(hint); hint != "" {
		b.WriteString("\nImage idea: " + hint + "\n")
	}
	if text = strings.TrimSpace(text); text != "" {
		b.WriteString("\nThe post it goes with (Indonesian):\n" + text + "\n")
	}
	if instruction = strings.TrimSpace(instruction); instruction != "" {
		b.WriteString("\nOwner's instruction (follow it first): " + instruction + "\n")
	}
	return b.String()
}

// Picture generates an image, or edits the given sources when there are any, and returns JPEG bytes.
func (c Client) Picture(ctx context.Context, prompt, size string, sources []Image) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 200*time.Second)
	defer cancel()
	var req *http.Request
	var err error
	if len(sources) == 0 {
		body, _ := json.Marshal(map[string]any{
			"model": c.Image, "prompt": prompt, "size": size, "n": 1, "quality": "medium", "output_format": "jpeg",
		})
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/images/generations", bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
	} else {
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		for k, v := range map[string]string{"model": c.Image, "prompt": prompt, "size": size, "quality": "medium", "output_format": "jpeg"} {
			if err := w.WriteField(k, v); err != nil {
				return nil, err
			}
		}
		for i, img := range sources {
			h := textproto.MIMEHeader{}
			h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="image[]"; filename="source-%d%s"`, i+1, extension(img.Mime)))
			h.Set("Content-Type", img.Mime)
			part, err := w.CreatePart(h)
			if err != nil {
				return nil, err
			}
			if _, err := part.Write(img.Data); err != nil {
				return nil, err
			}
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/images/edits", &buf)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", w.FormDataContentType())
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("OpenAI tidak bisa dihubungi: %w", err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	if err != nil {
		return nil, err
	}
	var payload struct {
		Data []struct {
			B64 string `json:"b64_json"`
		} `json:"data"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("OpenAI: respons gambar tidak terbaca (%s)", res.Status)
	}
	if payload.Error != nil {
		return nil, errors.New("OpenAI: " + payload.Error.Message)
	}
	if len(payload.Data) == 0 || payload.Data[0].B64 == "" {
		return nil, errors.New("OpenAI tidak mengirim gambar.")
	}
	return base64.StdEncoding.DecodeString(payload.Data[0].B64)
}

func extension(mime string) string {
	switch mime {
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	}
	return ".jpg"
}
