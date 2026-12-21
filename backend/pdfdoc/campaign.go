package pdfdoc

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	_ "golang.org/x/image/webp"
	"rsc.io/qr"

	"app/models"
	"app/posts"
)

type CampaignSummary struct {
	TotalPosts     int64
	PublishedCount int64
	ScheduledCount int64
	DraftCount     int64
	FailedCount    int64
	Views          int64
	Likes          int64
	Replies        int64
	Reposts        int64
	Quotes         int64
	Shares         int64
	EngagementRate float64
	AvgViews       int64
}

type CampaignReportInput struct {
	Campaign      models.Campaign
	Summary       CampaignSummary
	Posts         []posts.View
	Username      string
	Followers     int64
	Timezone      string
	RefreshedAt   *time.Time
	ShareURL      string
	IncludeDrafts bool
}

var monthsShortID = []string{
	"Jan", "Feb", "Mar", "Apr", "Mei", "Jun",
	"Jul", "Agu", "Sep", "Okt", "Nov", "Des",
}

func formatTimeID(t time.Time, tz string) string {
	loc, err := time.LoadLocation(tz)
	if err != nil || tz == "" {
		loc = time.FixedZone("WIB", 7*3600)
	}
	lt := t.In(loc)
	return fmt.Sprintf("%02d %s %d %02d:%02d", lt.Day(), monthsShortID[lt.Month()-1], lt.Year(), lt.Hour(), lt.Minute())
}

func formatDateID(t time.Time, tz string) string {
	loc, err := time.LoadLocation(tz)
	if err != nil || tz == "" {
		loc = time.FixedZone("WIB", 7*3600)
	}
	lt := t.In(loc)
	return fmt.Sprintf("%02d %s %d", lt.Day(), monthsShortID[lt.Month()-1], lt.Year())
}

func formatIntID(n int64) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	var out []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, byte(c))
	}
	if neg {
		return "-" + string(out)
	}
	return string(out)
}

func sanitize(s string) string {
	replacer := strings.NewReplacer(
		"\u2013", "-",
		"\u2014", "-",
		"\u2192", "->",
		"\u00d7", "x",
		"\u2022", "|",
		"\u2018", "'",
		"\u2019", "'",
		"\u201c", "\"",
		"\u201d", "\"",
		"\u00a0", " ",
	)
	replaced := replacer.Replace(strings.TrimSpace(s))
	var b strings.Builder
	b.Grow(len(replaced))
	for _, r := range replaced {
		if r >= 32 && r <= 126 {
			b.WriteRune(r)
		} else if r == '\n' {
			b.WriteRune('\n')
		} else if r == '\r' || r == '\t' {
			b.WriteRune(' ')
		}
	}
	return strings.TrimSpace(b.String())
}

func sanitizeSingleLine(s string) string {
	return strings.ReplaceAll(sanitize(s), "\n", " ")
}

func truncate(s string, maxLen int) string {
	r := []rune(sanitizeSingleLine(s))
	if len(r) <= maxLen {
		return string(r)
	}
	if maxLen <= 3 {
		return string(r[:maxLen])
	}
	return string(r[:maxLen-3]) + "..."
}

func statusLabelID(status string) string {
	switch status {
	case models.StatusPublished:
		return "Terbit"
	case models.StatusScheduled:
		return "Terjadwal"
	case models.StatusDraft:
		return "Draf"
	case models.StatusFailed:
		return "Gagal"
	default:
		return status
	}
}

func postTitleText(p posts.View) string {
	if strings.TrimSpace(p.Title) != "" {
		return p.Title
	}
	if len(p.Items) > 0 && strings.TrimSpace(p.Items[0].Text) != "" {
		return p.Items[0].Text
	}
	return "(Utas tanpa teks)"
}

func postER(p posts.View) float64 {
	if p.Metrics == nil || p.Metrics.Views <= 0 {
		return 0
	}
	inter := p.Metrics.Likes + p.Metrics.Replies + p.Metrics.Reposts + p.Metrics.Quotes + p.Metrics.Shares
	return float64(inter) / float64(p.Metrics.Views) * 100
}

func drawHeader(pdf *fpdf.Fpdf, pageW float64, title, clientName string) {
	// Charcoal Ink background (#18181B)
	pdf.SetFillColor(24, 24, 27)
	pdf.Rect(0, 0, pageW, 28, "F")
	// Utas Brand Yellow top bar (#FFCC00)
	pdf.SetFillColor(255, 204, 0)
	pdf.Rect(0, 0, pageW, 3.2, "F")

	// Emblem box
	pdf.SetFillColor(255, 204, 0)
	pdf.RoundedRect(14, 7.5, 12, 12, 2.2, "1234", "F")
	pdf.SetXY(14, 9.2)
	pdf.SetFont("Helvetica", "B", 13)
	pdf.SetTextColor(20, 20, 20)
	pdf.CellFormat(12, 8.5, "U", "", 0, "C", false, 0, "")

	// Title
	pdf.SetXY(29, 7.8)
	pdf.SetFont("Helvetica", "B", 12)
	pdf.SetTextColor(255, 255, 255)
	pdf.CellFormat(105, 6, "CAMPAIGN REPORT", "", 1, "L", false, 0, "")

	pdf.SetXY(29, 14.2)
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetTextColor(185, 185, 195)
	pdf.CellFormat(105, 5, truncate(title, 62), "", 0, "L", false, 0, "")

	// Right client badge
	if strings.TrimSpace(clientName) != "" {
		pdf.SetXY(136, 10.5)
		pdf.SetFont("Helvetica", "B", 9.5)
		pdf.SetTextColor(255, 204, 0)
		pdf.CellFormat(60, 6, truncate(strings.ToUpper(clientName), 30), "", 0, "R", false, 0, "")
	}
}

func setupFooter(pdf *fpdf.Fpdf, pageW float64, campaignName, tz string, generatedAt time.Time) {
	pdf.AliasNbPages("")
	pdf.SetFooterFunc(func() {
		pdf.SetY(-12)
		pdf.SetDrawColor(228, 228, 231)
		pdf.Line(14, pdf.GetY(), pageW-14, pdf.GetY())
		pdf.SetY(-10.5)
		pdf.SetFont("Helvetica", "", 7.5)
		pdf.SetTextColor(113, 113, 122)
		left := fmt.Sprintf("Utas | %s | Dicetak %s", truncate(campaignName, 45), formatTimeID(generatedAt, tz))
		pdf.CellFormat(135, 5, left, "", 0, "L", false, 0, "")
		pdf.CellFormat(47, 5, fmt.Sprintf("Halaman %d / {nb}", pdf.PageNo()), "", 0, "R", false, 0, "")
	})
}

func drawQRCode(pdf *fpdf.Fpdf, url string, x, y, size float64) {
	if strings.TrimSpace(url) == "" {
		return
	}
	code, err := qr.Encode(url, qr.L)
	if err != nil {
		return
	}
	pdf.SetFillColor(255, 255, 255)
	pdf.SetDrawColor(228, 228, 231)
	pdf.RoundedRect(x-1.5, y-1.5, size+3, size+3, 1.5, "1234", "FD")

	cell := size / float64(code.Size)
	pdf.SetFillColor(24, 24, 27)
	for py := 0; py < code.Size; py++ {
		for px := 0; px < code.Size; px++ {
			if code.Black(px, py) {
				pdf.Rect(x+float64(px)*cell, y+float64(py)*cell, cell+0.05, cell+0.05, "F")
			}
		}
	}
}

func loadMediaAsPNG(ctx context.Context, mediaID int64, name string) ([]byte, int, int, bool) {
	m, err := model.Query[models.Media]().Find(ctx, mediaID)
	if err != nil {
		return nil, 0, 0, false
	}
	raw, err := storage.Get(ctx, m.Path)
	if err != nil || len(raw) == 0 {
		return nil, 0, 0, false
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, 0, 0, false
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, 0, 0, false
	}
	b := img.Bounds()
	return buf.Bytes(), b.Dx(), b.Dy(), true
}

func BuildCampaignReportPDF(ctx context.Context, in CampaignReportInput, generatedAt time.Time) ([]byte, error) {
	const pageW = 210.0
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(14, 16, 14)
	pdf.SetAutoPageBreak(true, 16)
	setupFooter(pdf, pageW, in.Campaign.Name, in.Timezone, generatedAt)
	pdf.AddPage()

	drawHeader(pdf, pageW, in.Campaign.Name, in.Campaign.ClientName)

	// Campaign Info + QR Code Box
	pdf.SetY(34)
	infoW := 152.0
	if strings.TrimSpace(in.ShareURL) != "" {
		drawQRCode(pdf, in.ShareURL, 172, 34, 24)
		pdf.SetXY(168, 60.5)
		pdf.SetFont("Helvetica", "", 6.5)
		pdf.SetTextColor(113, 113, 122)
		pdf.CellFormat(32, 3.5, "Scan untuk versi live", "", 0, "C", false, 0, "")
	} else {
		infoW = 182.0
	}

	pdf.SetXY(14, 34)
	pdf.SetFont("Helvetica", "B", 15)
	pdf.SetTextColor(24, 24, 27)
	pdf.MultiCell(infoW, 6.5, sanitizeSingleLine(in.Campaign.Name), "", "L", false)

	metaParts := []string{}
	if in.Username != "" {
		metaParts = append(metaParts, fmt.Sprintf("Akun: @%s (%s pengikut)", sanitizeSingleLine(in.Username), formatIntID(in.Followers)))
	}
	if in.Campaign.ClientName != "" {
		metaParts = append(metaParts, "Brand/Client: "+sanitizeSingleLine(in.Campaign.ClientName))
	}
	if in.RefreshedAt != nil {
		metaParts = append(metaParts, "Sync: "+formatTimeID(*in.RefreshedAt, in.Timezone))
	}
	if len(metaParts) > 0 {
		pdf.SetX(14)
		pdf.SetFont("Helvetica", "", 8.5)
		pdf.SetTextColor(82, 82, 91)
		pdf.MultiCell(infoW, 4.5, strings.Join(metaParts, "  |  "), "", "L", false)
	}

	if strings.TrimSpace(in.Campaign.Description) != "" {
		pdf.Ln(1.5)
		pdf.SetX(14)
		pdf.SetFont("Helvetica", "", 8.5)
		pdf.SetTextColor(63, 63, 70)
		pdf.MultiCell(infoW, 4.3, truncate(in.Campaign.Description, 280), "", "L", false)
	}

	startY := pdf.GetY() + 4
	if startY < 66 {
		startY = 66
	}

	// 4 KPI Summary Boxes (2x2 grid)
	totalInter := in.Summary.Likes + in.Summary.Replies + in.Summary.Reposts + in.Summary.Quotes + in.Summary.Shares
	kpis := []struct {
		Label string
		Value string
		Sub   string
		Dark  bool
	}{
		{
			"TOTAL TAYANGAN (VIEWS)",
			formatIntID(in.Summary.Views),
			fmt.Sprintf("Rata-rata %s views / utas terbit", formatIntID(in.Summary.AvgViews)),
			true,
		},
		{
			"ENGAGEMENT RATE",
			fmt.Sprintf("%.2f%%", in.Summary.EngagementRate),
			fmt.Sprintf("Total %s interaksi audiens", formatIntID(totalInter)),
			false,
		},
		{
			"INTERAKSI UTAMA",
			fmt.Sprintf("%s Likes | %s Replies", formatIntID(in.Summary.Likes), formatIntID(in.Summary.Replies)),
			fmt.Sprintf("%s repost | %s quote | %s share", formatIntID(in.Summary.Reposts), formatIntID(in.Summary.Quotes), formatIntID(in.Summary.Shares)),
			false,
		},
		{
			"DELIVERABLES UTAS",
			fmt.Sprintf("%d Utas", in.Summary.TotalPosts),
			fmt.Sprintf("%d terbit | %d terjadwal | %d draf", in.Summary.PublishedCount, in.Summary.ScheduledCount, in.Summary.DraftCount),
			false,
		},
	}

	boxW := 88.0
	boxH := 21.0
	for i, k := range kpis {
		col := i % 2
		row := i / 2
		x := 14.0 + float64(col)*(boxW+6.0)
		y := startY + float64(row)*(boxH+4.5)
		if k.Dark {
			pdf.SetFillColor(24, 24, 27)
			pdf.SetDrawColor(24, 24, 27)
		} else {
			pdf.SetFillColor(250, 250, 249)
			pdf.SetDrawColor(228, 228, 231)
		}
		pdf.RoundedRect(x, y, boxW, boxH, 2.2, "1234", "FD")

		pdf.SetXY(x+4, y+2.8)
		pdf.SetFont("Helvetica", "B", 7)
		if k.Dark {
			pdf.SetTextColor(255, 204, 0)
		} else {
			pdf.SetTextColor(113, 113, 122)
		}
		pdf.CellFormat(boxW-8, 3.8, sanitize(k.Label), "", 1, "L", false, 0, "")

		pdf.SetXY(x+4, y+7.3)
		pdf.SetFont("Helvetica", "B", 12.5)
		if k.Dark {
			pdf.SetTextColor(255, 255, 255)
		} else {
			pdf.SetTextColor(24, 24, 27)
		}
		pdf.CellFormat(boxW-8, 6, sanitize(k.Value), "", 1, "L", false, 0, "")

		pdf.SetXY(x+4, y+14.2)
		pdf.SetFont("Helvetica", "", 7.5)
		if k.Dark {
			pdf.SetTextColor(212, 212, 216)
		} else {
			pdf.SetTextColor(113, 113, 122)
		}
		pdf.CellFormat(boxW-8, 4, sanitize(k.Sub), "", 1, "L", false, 0, "")
	}

	pdf.SetY(startY + 2*(boxH+4.5) + 3)

	// Visual Vector Bar Chart of Views per Published Post
	var pubPosts []posts.View
	var maxViews int64
	for _, p := range in.Posts {
		if p.Status == models.StatusPublished {
			pubPosts = append(pubPosts, p)
			if p.Metrics != nil && p.Metrics.Views > maxViews {
				maxViews = p.Metrics.Views
			}
		}
	}
	if len(pubPosts) > 0 && maxViews > 0 {
		pdf.SetFont("Helvetica", "B", 10.5)
		pdf.SetTextColor(24, 24, 27)
		pdf.CellFormat(182, 6, "Distribusi Tayangan per Utas Terbit", "", 1, "L", false, 0, "")
		pdf.Ln(1)

		limitBars := len(pubPosts)
		if limitBars > 8 {
			limitBars = 8
		}
		barMaxW := 96.0
		for i := 0; i < limitBars; i++ {
			p := pubPosts[i]
			var v int64
			if p.Metrics != nil {
				v = p.Metrics.Views
			}
			y := pdf.GetY()
			pdf.SetFont("Helvetica", "", 8)
			pdf.SetTextColor(63, 63, 70)
			pdf.SetXY(14, y)
			pdf.CellFormat(56, 5.5, truncate(fmt.Sprintf("#%d %s", i+1, postTitleText(p)), 34), "", 0, "L", false, 0, "")

			// Track
			pdf.SetFillColor(244, 244, 245)
			pdf.RoundedRect(72, y+1, barMaxW, 3.5, 1, "1234", "F")
			// Fill
			fillW := float64(v) / float64(maxViews) * barMaxW
			if fillW < 1.5 && v > 0 {
				fillW = 1.5
			}
			pdf.SetFillColor(255, 204, 0)
			pdf.RoundedRect(72, y+1, fillW, 3.5, 1, "1234", "F")

			pdf.SetXY(170, y)
			pdf.SetFont("Helvetica", "B", 8)
			pdf.SetTextColor(24, 24, 27)
			pdf.CellFormat(26, 5.5, formatIntID(v), "", 1, "R", false, 0, "")
		}
		pdf.Ln(4)
	}

	// Summary Table of All Posts
	pdf.SetFont("Helvetica", "B", 10.5)
	pdf.SetTextColor(24, 24, 27)
	pdf.CellFormat(182, 6.5, fmt.Sprintf("Ringkasan Daftar Utas (%d)", len(in.Posts)), "", 1, "L", false, 0, "")

	if len(in.Posts) == 0 {
		pdf.SetFont("Helvetica", "I", 9)
		pdf.SetTextColor(113, 113, 122)
		pdf.CellFormat(182, 6, "Belum ada utas pada campaign ini.", "", 1, "L", false, 0, "")
	} else {
		pdf.SetFillColor(24, 24, 27)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Helvetica", "B", 7.8)
		pdf.CellFormat(8, 7, "#", "1", 0, "C", true, 0, "")
		pdf.CellFormat(68, 7, "Judul / Hook Utas", "1", 0, "L", true, 0, "")
		pdf.CellFormat(20, 7, "Status", "1", 0, "C", true, 0, "")
		pdf.CellFormat(26, 7, "Tanggal", "1", 0, "L", true, 0, "")
		pdf.CellFormat(18, 7, "Views", "1", 0, "R", true, 0, "")
		pdf.CellFormat(14, 7, "Likes", "1", 0, "R", true, 0, "")
		pdf.CellFormat(14, 7, "Reply", "1", 0, "R", true, 0, "")
		pdf.CellFormat(14, 7, "ER", "1", 1, "R", true, 0, "")

		pdf.SetFont("Helvetica", "", 7.8)
		pdf.SetDrawColor(228, 228, 231)
		for idx, p := range in.Posts {
			if idx%2 == 1 {
				pdf.SetFillColor(250, 250, 249)
			} else {
				pdf.SetFillColor(255, 255, 255)
			}
			pdf.SetTextColor(24, 24, 27)

			var when string
			if p.PublishedAt != nil {
				when = formatDateID(*p.PublishedAt, in.Timezone)
			} else if p.ScheduledAt != nil {
				when = formatDateID(*p.ScheduledAt, in.Timezone)
			} else {
				when = "-"
			}
			var views, likes, replies int64
			if p.Metrics != nil {
				views = p.Metrics.Views
				likes = p.Metrics.Likes
				replies = p.Metrics.Replies
			}

			pdf.CellFormat(8, 6.5, fmt.Sprintf("%d", idx+1), "1", 0, "C", true, 0, "")
			pdf.CellFormat(68, 6.5, truncate(postTitleText(p), 39), "1", 0, "L", true, 0, "")
			pdf.CellFormat(20, 6.5, statusLabelID(p.Status), "1", 0, "C", true, 0, "")
			pdf.CellFormat(26, 6.5, when, "1", 0, "L", true, 0, "")
			pdf.CellFormat(18, 6.5, formatIntID(views), "1", 0, "R", true, 0, "")
			pdf.CellFormat(14, 6.5, formatIntID(likes), "1", 0, "R", true, 0, "")
			pdf.CellFormat(14, 6.5, formatIntID(replies), "1", 0, "R", true, 0, "")
			pdf.CellFormat(14, 6.5, fmt.Sprintf("%.1f%%", postER(p)), "1", 1, "R", true, 0, "")
		}
	}

	// Detail & Proof of Post per Utas
	if len(in.Posts) > 0 {
		pdf.AddPage()
		pdf.SetFont("Helvetica", "B", 12)
		pdf.SetTextColor(24, 24, 27)
		pdf.CellFormat(182, 7, "Detail & Bukti Tayang Tiap Utas", "", 1, "L", false, 0, "")
		pdf.Ln(2)

		for idx, p := range in.Posts {
			if pdf.GetY() > 240 {
				pdf.AddPage()
			}

			// Utas header bar
			y := pdf.GetY()
			pdf.SetFillColor(244, 244, 245)
			pdf.SetDrawColor(228, 228, 231)
			pdf.RoundedRect(14, y, 182, 13, 1.8, "1234", "FD")

			var when string
			if p.PublishedAt != nil {
				when = "Tayang " + formatTimeID(*p.PublishedAt, in.Timezone)
			} else if p.ScheduledAt != nil {
				when = "Jadwal " + formatTimeID(*p.ScheduledAt, in.Timezone)
			} else {
				when = "Draf"
			}

			pdf.SetXY(17, y+1.8)
			pdf.SetFont("Helvetica", "B", 9.5)
			pdf.SetTextColor(24, 24, 27)
			pdf.CellFormat(125, 4.8, truncate(fmt.Sprintf("#%d  %s", idx+1, postTitleText(p)), 70), "", 0, "L", false, 0, "")

			pdf.SetXY(142, y+1.8)
			pdf.SetFont("Helvetica", "B", 8)
			pdf.SetTextColor(82, 82, 91)
			pdf.CellFormat(51, 4.8, fmt.Sprintf("%s | %s", strings.ToUpper(statusLabelID(p.Status)), when), "", 1, "R", false, 0, "")

			pdf.SetXY(17, y+7.2)
			pdf.SetFont("Helvetica", "", 7.8)
			pdf.SetTextColor(82, 82, 91)
			if p.Metrics != nil {
				metricLine := fmt.Sprintf("Views: %s   Likes: %s   Replies: %s   Repost: %s   Quote: %s   Share: %s   ER: %.2f%%",
					formatIntID(p.Metrics.Views), formatIntID(p.Metrics.Likes), formatIntID(p.Metrics.Replies),
					formatIntID(p.Metrics.Reposts), formatIntID(p.Metrics.Quotes), formatIntID(p.Metrics.Shares), postER(p))
				pdf.CellFormat(176, 4.2, metricLine, "", 1, "L", false, 0, "")
			} else {
				pdf.CellFormat(176, 4.2, fmt.Sprintf("%d slide", len(p.Items)), "", 1, "L", false, 0, "")
			}

			pdf.SetY(y + 15)

			if p.Permalink != nil && *p.Permalink != "" {
				pdf.SetFont("Helvetica", "U", 7.5)
				pdf.SetTextColor(37, 99, 235)
				pdf.CellFormat(182, 4, sanitizeSingleLine(*p.Permalink), "", 1, "L", false, 0, *p.Permalink)
				pdf.Ln(1)
			}

			// Slides
			for sIdx, it := range p.Items {
				if pdf.GetY() > 258 {
					pdf.AddPage()
				}
				pdf.SetFont("Helvetica", "B", 7.5)
				pdf.SetTextColor(113, 113, 122)
				pdf.CellFormat(182, 4, fmt.Sprintf("Slide %d/%d", sIdx+1, len(p.Items)), "", 1, "L", false, 0, "")

				if strings.TrimSpace(it.Text) != "" {
					pdf.SetFont("Helvetica", "", 8.8)
					pdf.SetTextColor(39, 39, 42)
					pdf.MultiCell(182, 4.3, sanitize(it.Text), "", "L", false)
				}

				if len(it.Media) > 0 {
					pdf.Ln(1)
					imgX := 14.0
					maxRowH := 0.0
					for mIdx, m := range it.Media {
						pngData, wPx, hPx, ok := loadMediaAsPNG(ctx, m.ID, fmt.Sprintf("p%d_s%d_m%d", p.ID, sIdx, mIdx))
						if !ok || wPx <= 0 || hPx <= 0 {
							continue
						}
						targetH := 36.0
						targetW := targetH * float64(wPx) / float64(hPx)
						if targetW > 56.0 {
							targetW = 56.0
							targetH = targetW * float64(hPx) / float64(wPx)
						}
						if imgX+targetW > 196.0 {
							imgX = 14.0
							pdf.SetY(pdf.GetY() + maxRowH + 2)
							maxRowH = 0
						}
						if pdf.GetY()+targetH > 275 {
							pdf.AddPage()
							imgX = 14.0
							maxRowH = 0
						}
						imgKey := fmt.Sprintf("media_%d_%d_%d", p.ID, sIdx, mIdx)
						pdf.RegisterImageOptionsReader(imgKey, fpdf.ImageOptions{ImageType: "PNG"}, bytes.NewReader(pngData))
						pdf.ImageOptions(imgKey, imgX, pdf.GetY(), targetW, targetH, false, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")
						imgX += targetW + 3
						if targetH > maxRowH {
							maxRowH = targetH
						}
					}
					if maxRowH > 0 {
						pdf.SetY(pdf.GetY() + maxRowH + 2)
					}
				}
				pdf.Ln(1.5)
			}
			pdf.Ln(3)
		}
	}

	var out bytes.Buffer
	if err := pdf.Output(&out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
