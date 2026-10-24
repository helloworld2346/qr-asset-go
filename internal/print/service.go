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

const maxCopies = 1000  
  
func (s *Service) Labels(ctx context.Context, c httpkit.Claims, ids []string, presetName string, copies int) ([]byte, error) {  
	p, ok := presets[presetName]  
	if !ok {  
		presetName, p = "A4-3x8", presets["A4-3x8"]  
	}  
	if copies < 1 {  
		copies = 1  
	}  
	if copies > maxCopies {  
		copies = maxCopies  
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
  
	if copies > 1 {  
		expanded := make([]label, 0, len(labels)*copies)  
		for _, lb := range labels {  
			for n := 0; n < copies; n++ {  
				expanded = append(expanded, lb)  
			}  
		}  
		labels = expanded  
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
  
	const pad = 2.5  
  
	// Chiều cao từng dòng và khoảng cách giữa các khối chữ  
	const (  
		nameLH = 4.0   // line-height tên tài sản  
		deptLH = 3.6   // line-height phòng ban  
		gap1   = 1.2   // tên -> phòng ban  
		gap2   = 1.6   // phòng ban -> chip  
		chipH  = 5.5   // chiều cao chip code  
	)  
  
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
  
		// QR căn giữa theo chiều dọc, có viền mảnh  
		qrX := x + pad  
		qrY := y + (p.cellH-p.qrSize)/2  
		imgName := fmt.Sprintf("qr-%d", i)  
		opt := gofpdf.ImageOptions{ImageType: "PNG"}  
		pdf.RegisterImageOptionsReader(imgName, opt, bytes.NewReader(lb.png))  
		pdf.ImageOptions(imgName, qrX, qrY, p.qrSize, p.qrSize, false, opt, 0, "")  
		pdf.SetDrawColor(225, 225, 225)  
		pdf.Rect(qrX, qrY, p.qrSize, p.qrSize, "D")  
    
		// Đường kẻ dọc phân cách QR và phần chữ  
		divX := x + pad + p.qrSize + pad  
		pdf.SetDrawColor(225, 225, 225)  
		pdf.SetLineWidth(0.2)  
		pdf.Line(divX, y+pad+1, divX, y+p.cellH-pad-1)  
  
		// Vùng chữ  
		tx := divX + pad  
		tw := x + p.cellW - pad - tx  
  
		// Tính số dòng thực tế của tên (giới hạn 2 dòng) để đo chiều cao khối  
		pdf.SetFont(fontFamily, "B", 8.5)  
		nameLines := pdf.SplitText(lb.name, tw)  
		if len(nameLines) > 2 {  
			nameLines = nameLines[:2]  
		}  
		nameH := float64(len(nameLines)) * nameLH  
  
		// Chiều cao cả khối chữ: tên + phòng ban + chip  
		blockH := nameH + gap1 + deptLH + gap2 + chipH  
		startY := y + (p.cellH-blockH)/2  
		if startY < y+pad {  
			startY = y + pad  
		}  
  
		// Tên tài sản (đậm, đậm màu, tối đa 2 dòng)  
		pdf.SetXY(tx, startY)  
		pdf.SetTextColor(33, 37, 41)  
		pdf.SetFont(fontFamily, "B", 8.5)  
		pdf.MultiCell(tw, nameLH, strings.Join(nameLines, "\n"), "", "L", false)  
  
		// Phòng ban (xám, nhỏ)  
		pdf.SetXY(tx, startY+nameH+gap1)  
		pdf.SetTextColor(120, 120, 120)  
		pdf.SetFont(fontFamily, "", 7)  
		pdf.MultiCell(tw, deptLH, lb.dept, "", "L", false)  
  
		// Chip mã code: nền xám bo góc, chữ đậm căn giữa  
		chipY := startY + nameH + gap1 + deptLH + gap2  
		pdf.SetFillColor(240, 241, 243)  
		pdf.RoundedRect(tx, chipY, tw, chipH, 1.2, "1234", "F")  
		pdf.SetXY(tx, chipY)  
		pdf.SetTextColor(20, 20, 20)  
		pdf.SetFont(fontFamily, "B", 9)  
		pdf.CellFormat(tw, chipH, lb.code, "", 0, "C", false, 0, "")  
  
		// Reset về mặc định cho tem kế tiếp  
		pdf.SetTextColor(0, 0, 0)  
	}  
	return pdf  
}

func sanitize(s string) string {
	s = strings.ReplaceAll(s, "|", "/")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}
