package ai

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

var (
	scriptTag = regexp.MustCompile(`(?is)<script\b.*?</script\s*>|<script\b[^>]*/?>`)
	onAttr    = regexp.MustCompile(`(?i)\son[a-z]+\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)`)
	fences    = regexp.MustCompile("(?s)^```[a-zA-Z]*\\s*|\\s*```$")
)

type DesignInput struct {
	Text        string
	Hint        string
	Instruction string
	Previous    string
	Width       int
	Height      int
	PhotoURLs   []string
	Photos      []Image
}

// Design writes a self-contained HTML card that the browser renders into the post image.
func (c Client) Design(ctx context.Context, in DesignInput) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "Design one image for a Threads post as HTML. The browser screenshots the root element at exactly %dx%d px.\n\n", in.Width, in.Height)
	b.WriteString("Rules for the HTML:\n" +
		fmt.Sprintf("- Return one root <div> sized width:%dpx;height:%dpx;overflow:hidden. A <style> block inside it is fine.\n", in.Width, in.Height) +
		"- No <script>, no event handlers, no external CSS, fonts or images. Fonts: font-family: Inter, ui-sans-serif, system-ui, sans-serif.\n" +
		"- Text is Indonesian, short and large enough to read on a phone. Casual, like the post itself.\n" +
		"- Use only numbers and facts found in the post, the image idea or the attached photos. Never invent data.\n" +
		"- Looks like a clean, confident editorial card: one clear focal point, generous spacing, at most two accent colors. No emoji, no fake app chrome, no gradients as decoration for its own sake.\n")
	if len(in.PhotoURLs) > 0 {
		b.WriteString("- The owner's photos are attached. Use them with <img src=\"...\"> using exactly these URLs, in this order: " + strings.Join(in.PhotoURLs, ", ") + ". To zoom into a detail, put the <img> in an overflow:hidden box and scale or position it.\n")
	}
	if h := strings.TrimSpace(in.Hint); h != "" {
		b.WriteString("\nImage idea: " + h + "\n")
	}
	if t := strings.TrimSpace(in.Text); t != "" {
		b.WriteString("\nThe post:\n" + t + "\n")
	}
	if p := strings.TrimSpace(in.Previous); p != "" {
		b.WriteString("\nCurrent HTML to revise (keep what the owner did not ask to change):\n" + p + "\n")
	}
	if i := strings.TrimSpace(in.Instruction); i != "" {
		b.WriteString("\nOwner's instruction (follow it first): " + i + "\n")
	}
	var out struct {
		HTML string `json:"html"`
	}
	err := c.complete(ctx, "You are a senior visual designer who writes precise, self-contained HTML and CSS.", b.String(), in.Photos, "design", object(map[string]any{"html": str}), &out)
	return SanitizeHTML(out.HTML), err
}

// SanitizeHTML drops scripts and inline handlers; the page renders it in a sandboxed frame as well.
func SanitizeHTML(s string) string {
	s = strings.TrimSpace(fences.ReplaceAllString(strings.TrimSpace(s), ""))
	s = scriptTag.ReplaceAllString(s, "")
	return onAttr.ReplaceAllString(s, "")
}
