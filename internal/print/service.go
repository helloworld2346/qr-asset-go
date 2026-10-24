package print

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"strings"

	"github.com/jung-kurt/gofpdf/v2"
	qrcode "github.com/skip2/go-qrcode"

	"github.com/helloworld2346/qr-asset-go/internal/audit"
	dbgen "github.com/helloworld2346/qr-asset-go/internal/platform/db/gen"
	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"
)

//go:embed fonts/DejaVuSans.ttf
var fontRegular []byte

//go:embed fonts/DejaVuSans-Bold.ttf
var fontBold []byte

const fontFamily = "DejaVu"

var ErrNoAssets = httpkit.ErrBadRequest.With("NO_PRINTABLE_ASSETS", "no printable assets in scope")

type preset struct {
	cols, rows       int
	marginX, marginY float64
	cellW, cellH     float64
	qrSize           float64
}

var presets = map[string]preset{
	"A4-3x8": {cols: 3, rows: 8, marginX: 7, marginY: 8, cellW: 65, cellH: 34, qrSize: 24},
	"A4-2x5": {cols: 2, rows: 5, marginX: 10, marginY: 12, cellW: 95, cellH: 54, qrSize: 40},
}

type Service struct {
	q       dbgen.Querier
	rec     *audit.Recorder
	baseURL string
	payload string // "url" or "text"
}

func NewService(q dbgen.Querier, rec *audit.Recorder, publicBaseURL, payload string) *Service {
	if payload != "text" {
		payload = "url"
	}
	return &Service{
		q: q, rec: rec,
		baseURL: strings.TrimSuffix(publicBaseURL, "/"),
		payload: payload,
	}
}

func (s *Service) record(actor string, ids []string, presetName string) {
	if s.rec == nil {
		return
	}
	s.rec.Record(audit.Entry{
		ActorID: actor, Action: "asset.print_labels",
		Entity: "asset", EntityID: "",
		Detail: map[string]any{"ids": ids, "count": len(ids), "label_preset": presetName},
	})
}

type label struct {
	code string
	name string
	dept string
	png  []byte
}

func (s *Service) Labels(ctx context.Context, c httpkit.Claims, ids []string, presetName string) ([]byte, error) {
	p, ok := presets[presetName]
	if !ok {
		presetName, p = "A4-3x8", presets["A4-3x8"]
	}

	scope := ""
	if c.Role != "admin" {
		scope = c.DepartmentID
	}

	labels := make([]label, 0, len(ids))
	printed := make([]string, 0, len(ids))
	for _, id := range ids {
		a, err := s.q.GetAssetByID(ctx, id)
		if err != nil {
			continue
		}
		if scope != "" && a.DepartmentID != scope {
			continue
		}

		deptName := ""
		if d, err := s.q.GetDepartmentByID(ctx, a.DepartmentID); err == nil {
			deptName = d.Name
		}

		var content string
		if s.payload == "text" {
			catName := ""
			if cat, err := s.q.GetCategoryByID(ctx, a.CategoryID); err == nil {
				catName = cat.Name
			}
			content = fmt.Sprintf("TS|%s|%s|%s|%s|%s",
				a.Code, sanitize(a.Name), sanitize(catName), sanitize(deptName), a.Status)
		} else {
			content = s.baseURL + "/scan/" + a.Code
		}

		png, err := qrcode.Encode(content, qrcode.Medium, 256)
		if err != nil {
			return nil, fmt.Errorf("encode qr: %w", err)
		}
		labels = append(labels, label{code: a.Code, name: a.Name, dept: deptName, png: png})
		printed = append(printed, id)
	}

	if len(labels) == 0 {
		return nil, ErrNoAssets
	}

	pdf := renderPDF(p, labels)
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("render pdf: %w", err)
	}

	s.record(c.UserID, printed, presetName)
	return buf.Bytes(), nil
}

func renderPDF(p preset, labels []label) *gofpdf.Fpdf {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddUTF8FontFromBytes(fontFamily, "", fontRegular)
	pdf.AddUTF8FontFromBytes(fontFamily, "B", fontBold)
	pdf.SetMargins(p.marginX, p.marginY, p.marginX)
	pdf.SetAutoPageBreak(false, 0)

	perPage := p.cols * p.rows
	for i, lb := range labels {
		pos := i % perPage
		if pos == 0 {
			pdf.AddPage()
		}
		col := pos % p.cols
		row := pos / p.cols
		x := p.marginX + float64(col)*p.cellW
		y := p.marginY + float64(row)*p.cellH

		pdf.Rect(x, y, p.cellW, p.cellH, "D")

		imgName := fmt.Sprintf("qr-%d", i)
		opt := gofpdf.ImageOptions{ImageType: "PNG"}
		pdf.RegisterImageOptionsReader(imgName, opt, bytes.NewReader(lb.png))
		pdf.ImageOptions(imgName, x+2, y+(p.cellH-p.qrSize)/2, p.qrSize, p.qrSize, false, opt, 0, "")

		tx := x + p.qrSize + 4
		tw := p.cellW - p.qrSize - 6

		pdf.SetXY(tx, y+3)
		pdf.SetFont(fontFamily, "B", 8)
		pdf.MultiCell(tw, 3.6, lb.name, "", "L", false)

		pdf.SetX(tx)
		pdf.SetFont(fontFamily, "", 7)
		pdf.MultiCell(tw, 3.4, lb.dept, "", "L", false)

		pdf.SetX(tx)
		pdf.SetFont(fontFamily, "B", 8)
		pdf.MultiCell(tw, 3.6, lb.code, "", "L", false)
	}
	return pdf
}

func sanitize(s string) string {
	s = strings.ReplaceAll(s, "|", "/")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}
