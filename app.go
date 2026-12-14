package report

import (
	"fmt"
	"strings"
	"time"

	"github.com/asmadeusx/kyocera-pagecount/internal/storage"
)

// ReportConfig — настройки генерации отчёта
type ReportConfig struct {
	Language string
	Theme    string
	Period   string
}

func GenerateHTMLReport(printers []storage.Printer, config ReportConfig) (string, error) {
	if config.Language == "" {
		config.Language = "ru"
	}
	if config.Theme == "" {
		config.Theme = "light"
	}
	if config.Period == "" {
		config.Period = "all"
	}
	return buildHTML(filterByPeriod(printers, config.Period), config), nil
}

func filterByPeriod(printers []storage.Printer, period string) []storage.Printer {
	if period == "all" {
		return printers
	}
	now := time.Now()
	var cutoff time.Time
	switch period {
	case "week":
		cutoff = now.AddDate(0, 0, -7)
	case "month":
		cutoff = now.AddDate(0, -1, 0)
	default:
		return printers
	}
	filtered := make([]storage.Printer, 0, len(printers))
	for _, p := range printers {
		var h []storage.Snapshot
		for _, s := range p.History {
			if s.Date.After(cutoff) {
				h = append(h, s)
			}
		}
		p.History = h
		filtered = append(filtered, p)
	}
	return filtered
}

func buildHTML(printers []storage.Printer, config ReportConfig) string {
	tr := getTranslations(config.Language)
	timeline := storage.BuildTimeline(printers, 5)

	var sb strings.Builder
	sb.WriteString("<!DOCTYPE html>\n<html lang=\"")
	sb.WriteString(config.Language)
	sb.WriteString("\">\n<head>\n  <meta charset=\"UTF-8\">\n")
	sb.WriteString("  <meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\">\n")
	sb.WriteString("  <title>Kyocera PageCount - ")
	sb.WriteString(tr["report_title"])
	sb.WriteString("</title>\n  <style>\n")
	sb.WriteString(getCSS(config.Theme))
	sb.WriteString("  </style>\n</head>\n<body>\n")

	sb.WriteString("  <header>\n    <h1>Kyocera PageCount</h1>\n    <p class=\"subtitle\">")
	sb.WriteString(tr["report_subtitle"])
	sb.WriteString("</p>\n    <p class=\"generated\">")
	sb.WriteString(fmt.Sprintf(tr["generated_at"], time.Now().Format("02.01.2006 15:04")))
	sb.WriteString("</p>\n  </header>\n\n")

	sb.WriteString("  <section class=\"summary\">\n    <h2>")
	sb.WriteString(tr["summary"])
	sb.WriteString("</h2>\n    <div class=\"stats\">\n")
	sb.WriteString(fmt.Sprintf("      <div class=\"stat\"><span class=\"stat-value\">%d</span><span class=\"stat-label\">%s</span></div>\n",
		len(printers), tr["total_printers"]))
	totalPages := 0
	for _, p := range printers {
		if len(p.History) > 0 {
			totalPages += p.History[len(p.History)-1].Count
		}
	}
	sb.WriteString(fmt.Sprintf("      <div class=\"stat\"><span class=\"stat-value\">%s</span><span class=\"stat-label\">%s</span></div>\n",
		formatNumber(totalPages), tr["total_pages"]))
	sb.WriteString("    </div>\n  </section>\n\n")

	sb.WriteString("  <section class=\"printers\">\n    <h2>")
	sb.WriteString(tr["printers_list"])
	sb.WriteString("</h2>\n    <div class=\"table-scroll\">\n    <table>\n      <thead>\n        <tr>\n")
	sb.WriteString("          <th>#</th>\n          <th>")
	sb.WriteString(tr["col_name"])
	sb.WriteString("</th>\n          <th>IP</th>\n          <th>")
	sb.WriteString(tr["col_model"])
	sb.WriteString("</th>\n          <th>")
	sb.WriteString(tr["col_current"])
	sb.WriteString("</th>\n")
	if len(timeline.Dates) == 0 {
		sb.WriteString("          <th class=\"th-date\">—</th>\n")
	}
	for _, d := range timeline.Dates {
		sb.WriteString(fmt.Sprintf("          <th class=\"th-date\">%s</th>\n", d))
	}
	sb.WriteString("          <th>")
	sb.WriteString(tr["col_last_poll"])
	sb.WriteString("</th>\n          <th>")
	sb.WriteString(tr["col_comment"])
	sb.WriteString("</th>\n        </tr>\n      </thead>\n      <tbody>\n")

	for i, p := range printers {
		rowClass := getRowClass(p)
		currentCount := 0
		lastPoll := ""
		if len(p.History) > 0 {
			currentCount = p.History[len(p.History)-1].Count
			lastPoll = p.History[len(p.History)-1].Date.Format("02.01.2006 15:04")
		}

		sb.WriteString(fmt.Sprintf("        <tr class=\"%s\">\n", rowClass))
		sb.WriteString(fmt.Sprintf("          <td>%d</td>\n", i+1))
		sb.WriteString(fmt.Sprintf("          <td>%s</td>\n", escapeHTML(p.Name)))
		sb.WriteString(fmt.Sprintf("          <td>%s</td>\n", p.IP))
		sb.WriteString(fmt.Sprintf("          <td>%s</td>\n", escapeHTML(p.Model)))
		sb.WriteString(fmt.Sprintf("          <td class=\"count\">%s</td>\n", formatNumber(currentCount)))

		cells := timeline.Cells[p.IP]
		if len(timeline.Dates) == 0 {
			sb.WriteString("          <td class=\"cell-empty\">—</td>\n")
		}
		for _, c := range cells {
			sb.WriteString("          " + timelineCellHTML(c) + "\n")
		}

		sb.WriteString(fmt.Sprintf("          <td>%s</td>\n", lastPoll))
		sb.WriteString(fmt.Sprintf("          <td>%s</td>\n", escapeHTML(p.Comment)))
		sb.WriteString("        </tr>\n")
	}

	sb.WriteString("      </tbody>\n    </table>\n    </div>\n  </section>\n\n")

	sb.WriteString("  <footer>\n    <p class=\"disclaimer\">")
	sb.WriteString(tr["disclaimer"])
	sb.WriteString("</p>\n    <p class=\"license\">Licensed under GNU GPLv3</p>\n  </footer>\n")
	sb.WriteString("</body>\n</html>")
	return sb.String()
}

func timelineCellHTML(c storage.TimelineCell) string {
	if !c.HasValue {
		return "<td class=\"cell-empty\">—</td>"
	}
	s := fmt.Sprintf("<td class=\"cell-value\">%s", formatNumber(c.Value))
	if c.HasDelta {
		cls, txt := "delta-zero", "0"
		if c.Delta > 0 {
			cls, txt = "delta-pos", fmt.Sprintf("+%d", c.Delta)
		} else if c.Delta < 0 {
			cls, txt = "delta-neg", fmt.Sprintf("%d", c.Delta)
		}
		s += fmt.Sprintf(" <span class=\"%s\">(%s)</span>", cls, txt)
	}
	return s + "</td>"
}

func getRowClass(p storage.Printer) string {
	if !p.Thresholds.Enabled || len(p.History) == 0 {
		return ""
	}
	current := p.History[len(p.History)-1].Count
	if current >= p.Thresholds.Critical {
		return "critical"
	}
	if current >= p.Thresholds.Warning {
		return "warning"
	}
	return ""
}

func formatNumber(n int) string {
	if n == 0 {
		return "0"
	}
	s := fmt.Sprintf("%d", n)
	var result strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result.WriteString(" ")
		}
		result.WriteRune(c)
	}
	return result.String()
}

func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}

func getCSS(theme string) string {
	baseCSS := `
    * { margin: 0; padding: 0; box-sizing: border-box; }
    body {
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
      line-height: 1.6; padding: 20px;
    }
    header { margin-bottom: 30px; padding-bottom: 20px; border-bottom: 2px solid #333; }
    h1 { font-size: 2em; margin-bottom: 10px; }
    .subtitle { color: #666; font-size: 1.1em; }
    .generated { color: #999; font-size: 0.9em; margin-top: 10px; }
    .summary { margin-bottom: 30px; }
    .stats { display: flex; gap: 30px; margin-top: 15px; }
    .stat { display: flex; flex-direction: column; }
    .stat-value { font-size: 2em; font-weight: bold; }
    .stat-label { color: #666; font-size: 0.9em; }
    .table-scroll { overflow-x: auto; }
    .table-scroll::-webkit-scrollbar { height: 10px; }
    .table-scroll::-webkit-scrollbar-track { background: #eee; border-radius: 5px; }
    .table-scroll::-webkit-scrollbar-thumb { background: #bbb; border-radius: 5px; }
    .table-scroll::-webkit-scrollbar-thumb:hover { background: #0066cc; }
    table { width: 100%; border-collapse: collapse; margin-top: 15px; font-size: 13px; }
    th, td { padding: 10px 12px; text-align: left; border-bottom: 1px solid #ddd; white-space: nowrap; }
    th { background: #f5f5f5; font-weight: 600; }
    .th-date { font-size: 0.9em; }
    .count { font-weight: bold; font-size: 1.05em; }
    .cell-value { font-weight: 600; }
    .cell-empty { color: #999; }
    .delta-pos { color: #0066cc; }
    .delta-neg { color: #dc3545; }
    .delta-zero { color: #999; }
    .warning { background: #fff3cd; }
    .critical { background: #f8d7da; }
    footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; font-size: 0.85em; color: #999; }
    .disclaimer { font-style: italic; margin-bottom: 10px; }
  `
	if theme == "dark" {
		baseCSS += `
    body { background: #1e1e1e; color: #e0e0e0; }
    header { border-bottom-color: #e0e0e0; }
    .subtitle, .stat-label { color: #aaa; }
    th { background: #2d2d2d; }
    td { border-bottom-color: #444; }
    .table-scroll::-webkit-scrollbar-track { background: #2d2d2d; }
    .table-scroll::-webkit-scrollbar-thumb { background: #555; }
    .table-scroll::-webkit-scrollbar-thumb:hover { background: #4da6ff; }
    .cell-empty, .delta-zero { color: #888; }
    .delta-pos { color: #4da6ff; }
    .warning { background: #5c4a1e; }
    .critical { background: #5c1e1e; }
    footer { border-top-color: #444; }
  `
	}
	baseCSS += `
    @page { size: A4 landscape; margin: 10mm; }
    @media print {
      body { padding: 0; background: white; color: black; font-size: 11px; }
      header { border-bottom-color: black; }
      table { font-size: 10px; }
      th, td { padding: 6px 8px; }
      .warning, .critical { background: white; }
      .warning td:first-child, .critical td:first-child { border-left: 4px solid; }
      .warning td:first-child { border-left-color: orange; }
      .critical td:first-child { border-left-color: red; }
      .delta-pos { color: #0066cc; }
      .cell-empty, .delta-zero { color: #999; }
      footer { border-top-color: black; }
      .table-scroll { overflow: visible; }
    }
  `
	return baseCSS
}

func getTranslations(lang string) map[string]string {
	if lang == "en" {
		return map[string]string{
			"report_title":    "Report",
			"report_subtitle": "Printer page count monitoring report",
			"generated_at":    "Generated at: %s",
			"summary":         "Summary",
			"total_printers":  "Total printers",
			"total_pages":     "Total pages",
			"printers_list":   "Printers",
			"col_name":        "Name",
			"col_model":       "Model",
			"col_current":     "Current count",
			"col_last_poll":   "Last poll",
			"col_comment":     "Comment",
			"disclaimer":      "Kyocera PageCount is an independent project. Kyocera® is a registered trademark of Kyocera Corporation.",
		}
	}
	return map[string]string{
		"report_title":    "Отчёт",
		"report_subtitle": "Отчёт по мониторингу счётчиков страниц принтеров",
		"generated_at":    "Сформирован: %s",
		"summary":         "Сводка",
		"total_printers":  "Всего принтеров",
		"total_pages":     "Всего страниц",
		"printers_list":   "Принтеры",
		"col_name":        "Имя",
		"col_model":       "Модель",
		"col_current":     "Текущий счётчик",
		"col_last_poll":   "Последний опрос",
		"col_comment":     "Комментарий",
		"disclaimer":      "Kyocera PageCount — независимый проект. Kyocera® является зарегистрированной торговой маркой Kyocera Corporation.",
	}
}
