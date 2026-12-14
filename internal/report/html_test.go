package report

import (
	"strings"
	"testing"
	"time"

	"github.com/asmadeusx/kyocera-pagecount/internal/storage"
)

func TestGenerateHTMLReport(t *testing.T) {
	now := time.Now()
	printers := []storage.Printer{
		{
			IP:    "192.168.1.100",
			Name:  "Test Printer 1",
			Model: "Kyocera ECOSYS M2040dn",
			History: []storage.Snapshot{
				{Date: now.AddDate(0, 0, -2), Count: 1000},
				{Date: now.AddDate(0, 0, -1), Count: 1500},
				{Date: now, Count: 1503},
			},
		},
		{
			IP:    "192.168.1.101",
			Name:  "Test Printer 2",
			Model: "Kyocera ECOSYS M3045dn",
			History: []storage.Snapshot{
				{Date: now, Count: 50000},
			},
			Thresholds: storage.ThresholdConfig{Enabled: true, Warning: 40000, Critical: 60000},
		},
	}

	html, err := GenerateHTMLReport(printers, ReportConfig{Language: "ru", Theme: "light", Period: "all"})
	if err != nil {
		t.Fatalf("ошибка генерации отчёта: %v", err)
	}

	for _, want := range []string{"Test Printer 1", "1 503", "+500", "+3", "warning", "Kyocera PageCount", "disclaimer"} {
		if !strings.Contains(html, want) {
			t.Errorf("HTML не содержит %q", want)
		}
	}
	// У позднего принтера первые колонки-даты пустые
	if !strings.Contains(html, "cell-empty") {
		t.Error("HTML не содержит пустых ячеек для принтера без ранней истории")
	}
}

func TestGenerateHTMLReportEnglish(t *testing.T) {
	html, err := GenerateHTMLReport([]storage.Printer{}, ReportConfig{Language: "en", Theme: "light"})
	if err != nil {
		t.Fatalf("ошибка генерации отчёта: %v", err)
	}
	if !strings.Contains(html, "Report") || !strings.Contains(html, "Total printers") {
		t.Error("HTML не содержит английские строки")
	}
}

func TestFormatNumber(t *testing.T) {
	tests := []struct {
		input int
		want  string
	}{
		{0, "0"}, {100, "100"}, {1000, "1 000"}, {1234567, "1 234 567"},
	}
	for _, tt := range tests {
		if got := formatNumber(tt.input); got != tt.want {
			t.Errorf("formatNumber(%d) = %s, want %s", tt.input, got, tt.want)
		}
	}
}

func TestTimelineColumns(t *testing.T) {
	now := time.Now()
	printers := []storage.Printer{
		{
			IP:   "192.168.1.10",
			Name: "A",
			History: []storage.Snapshot{
				{Date: now.AddDate(0, 0, -1), Count: 40211},
				{Date: now, Count: 40235},
			},
		},
	}
	html, err := GenerateHTMLReport(printers, ReportConfig{Language: "ru"})
	if err != nil {
		t.Fatalf("ошибка: %v", err)
	}
	if !strings.Contains(html, now.Format("02.01.2006")) {
		t.Error("в заголовке нет сегодняшней даты")
	}
	if !strings.Contains(html, "40 235") || !strings.Contains(html, "(+24)") {
		t.Error("ячейка должна содержать значение и дельту в скобках")
	}
}

func TestGetRowClass(t *testing.T) {
	p := storage.Printer{
		Thresholds: storage.ThresholdConfig{Enabled: true, Warning: 50000, Critical: 100000},
		History:    []storage.Snapshot{{Count: 75000}},
	}
	if got := getRowClass(p); got != "warning" {
		t.Errorf("getRowClass() = %s, want warning", got)
	}
	p.History[0].Count = 150000
	if got := getRowClass(p); got != "critical" {
		t.Errorf("getRowClass() = %s, want critical", got)
	}
}
