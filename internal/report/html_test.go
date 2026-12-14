package report

import (
	"strings"
	"testing"
	"time"

	"github.com/asmadeusx/kyocera-pagecount/internal/storage"
)

func TestGenerateHTMLReport(t *testing.T) {
	printers := []storage.Printer{
		{
			IP:    "192.168.1.100",
			Name:  "Test Printer 1",
			Model: "Kyocera ECOSYS M2040dn",
			History: []storage.Snapshot{
				{Date: time.Now().Add(-24 * time.Hour), Count: 1000, Delta: 0},
				{Date: time.Now(), Count: 1500, Delta: 500},
			},
		},
		{
			IP:    "192.168.1.101",
			Name:  "Test Printer 2",
			Model: "Kyocera ECOSYS M3045dn",
			History: []storage.Snapshot{
				{Date: time.Now(), Count: 50000, Delta: 0},
			},
			Thresholds: storage.ThresholdConfig{
				Enabled:  true,
				Warning:  40000,
				Critical: 60000,
			},
		},
	}

	config := ReportConfig{
		Language: "ru",
		Theme:    "light",
		Period:   "all",
	}

	html, err := GenerateHTMLReport(printers, config)
	if err != nil {
		t.Fatalf("ошибка генерации отчёта: %v", err)
	}

	// Проверяем, что HTML содержит нужные элементы
	if !strings.Contains(html, "Test Printer 1") {
		t.Error("HTML не содержит имя первого принтера")
	}
	if !strings.Contains(html, "1 500") {
		t.Error("HTML не содержит отформатированный счётчик 1500")
	}
	if !strings.Contains(html, "+500") {
		t.Error("HTML не содержит дельту +500")
	}
	if !strings.Contains(html, "warning") {
		t.Error("HTML не содержит класс warning для второго принтера")
	}
	if !strings.Contains(html, "Kyocera PageCount") {
		t.Error("HTML не содержит заголовок")
	}
	if !strings.Contains(html, "disclaimer") {
		t.Error("HTML не содержит дисклеймер")
	}
}

func TestGenerateHTMLReportEnglish(t *testing.T) {
	printers := []storage.Printer{}
	config := ReportConfig{
		Language: "en",
		Theme:    "light",
	}

	html, err := GenerateHTMLReport(printers, config)
	if err != nil {
		t.Fatalf("ошибка генерации отчёта: %v", err)
	}

	if !strings.Contains(html, "Report") {
		t.Error("HTML не содержит английский заголовок")
	}
	if !strings.Contains(html, "Total printers") {
		t.Error("HTML не содержит английскую метку")
	}
}

func TestFormatNumber(t *testing.T) {
	tests := []struct {
		input int
		want  string
	}{
		{0, "0"},
		{100, "100"},
		{1000, "1 000"},
		{1234567, "1 234 567"},
	}

	for _, tt := range tests {
		got := formatNumber(tt.input)
		if got != tt.want {
			t.Errorf("formatNumber(%d) = %s, want %s", tt.input, got, tt.want)
		}
	}
}

func TestDeltasFormatting(t *testing.T) {
	// Просто проверяем, что buildHTML корректно рендерит дельты
	printers := []storage.Printer{
		{
			IP:    "192.168.1.100",
			Name:  "Test",
			Model: "Test Model",
			History: []storage.Snapshot{
				{Date: time.Now().Add(-2 * time.Hour), Count: 1000, Delta: 0},
				{Date: time.Now().Add(-1 * time.Hour), Count: 1500, Delta: 500},
				{Date: time.Now(), Count: 1503, Delta: 3},
			},
		},
	}

	cfg := ReportConfig{Language: "ru", Theme: "light", Period: "all"}
	html, err := GenerateHTMLReport(printers, cfg)
	if err != nil {
		t.Fatalf("ошибка генерации: %v", err)
	}

	// Проверяем, что в HTML есть обе дельты
	if !strings.Contains(html, "+500") {
		t.Error("HTML не содержит дельту +500")
	}
	if !strings.Contains(html, "+3") {
		t.Error("HTML не содержит дельту +3")
	}
}

func TestGetRowClass(t *testing.T) {
	p := storage.Printer{
		Thresholds: storage.ThresholdConfig{
			Enabled:  true,
			Warning:  50000,
			Critical: 100000,
		},
		History: []storage.Snapshot{
			{Count: 75000},
		},
	}

	got := getRowClass(p)
	if got != "warning" {
		t.Errorf("getRowClass() = %s, want warning", got)
	}

	p.History[0].Count = 150000
	got = getRowClass(p)
	if got != "critical" {
		t.Errorf("getRowClass() = %s, want critical", got)
	}
}
