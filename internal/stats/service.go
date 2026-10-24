package stats

import (
	"context"
	"time"

	dbgen "github.com/helloworld2346/qr-asset-go/internal/platform/db/gen"
	"github.com/helloworld2346/qr-asset-go/internal/platform/httpkit"
)

type Service struct{ q dbgen.Querier }

func NewService(q dbgen.Querier) *Service { return &Service{q: q} }

type StatusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

type DepartmentCount struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type ScanDay struct {
	Day   string `json:"day"`
	Scans int64  `json:"scans"`
}

type DashboardResponse struct {
	Total        int64             `json:"total"`
	InUse        int64             `json:"in_use"`
	Attention    int64             `json:"attention"`
	Printed      int64             `json:"printed"`
	ScannedToday int64             `json:"scanned_today"`
	ByStatus     []StatusCount     `json:"by_status"`
	ByDepartment []DepartmentCount `json:"by_department"`
	Scans7d      []ScanDay         `json:"scans_7d"`
}

func (s *Service) Dashboard(ctx context.Context, c *httpkit.Claims) (*DashboardResponse, error) {
	dept := ""
	if c.Role != "admin" {
		dept = c.DepartmentID
	}

	total, err := s.q.StatsCountAssets(ctx, dbgen.StatsCountAssetsParams{Column1: dept, DepartmentID: dept})
	if err != nil {
		return nil, err
	}
	printed, err := s.q.StatsCountPrinted(ctx, dbgen.StatsCountPrintedParams{Column1: dept, DepartmentID: dept})
	if err != nil {
		return nil, err
	}
	byStatus, err := s.q.StatsByStatus(ctx, dbgen.StatsByStatusParams{Column1: dept, DepartmentID: dept})
	if err != nil {
		return nil, err
	}
	byDept, err := s.q.StatsByDepartment(ctx, dbgen.StatsByDepartmentParams{Column1: dept, ID: dept})
	if err != nil {
		return nil, err
	}
	scans7d, err := s.q.StatsScansLast7Days(ctx, dbgen.StatsScansLast7DaysParams{Column1: dept, DepartmentID: dept})
	if err != nil {
		return nil, err
	}
	scannedToday, err := s.q.StatsScansToday(ctx, dbgen.StatsScansTodayParams{Column1: dept, DepartmentID: dept})
	if err != nil {
		return nil, err
	}

	resp := &DashboardResponse{
		Total:        total,
		Printed:      printed,
		ScannedToday: scannedToday,
		ByStatus:     []StatusCount{},
		ByDepartment: []DepartmentCount{},
		Scans7d:      []ScanDay{},
	}
	for _, r := range byStatus {
		resp.ByStatus = append(resp.ByStatus, StatusCount{Status: string(r.Status), Count: r.Cnt})
		switch r.Status {
		case "IN_USE":
			resp.InUse += r.Cnt
		case "BROKEN", "PENDING_LIQUIDATION":
			resp.Attention += r.Cnt
		}
	}
	for _, r := range byDept {
		resp.ByDepartment = append(resp.ByDepartment, DepartmentCount{ID: r.ID, Name: r.Name, Count: r.Cnt})
	}
	dayMap := map[string]int64{}
	for _, r := range scans7d {
		dayMap[r.Day.Format("2006-01-02")] = r.Cnt
	}
	for i := 6; i >= 0; i-- {
		d := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		resp.Scans7d = append(resp.Scans7d, ScanDay{Day: d, Scans: dayMap[d]})
	}
	return resp, nil
}
