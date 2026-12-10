package report

import (
	"fmt"
	"strings"
	"time"

	"github.com/asmadeusx/kyocera-pagecount/internal/storage"
)

// ReportConfig — настройки генерации отчёта
type ReportConfig struct {
	Language string // "ru" или "en"
	Theme    string // "light" или "dark"
	Period   string // "all", "month", "week"
}

// GenerateHTMLReport генерирует HTML-отчёт по списку принтеров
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

	// Фильтруем принтеры по периоду
	filtered := filterByPeriod(printers, config.Period)

	// Генерируем HTML
	html := buildHTML(filtered, config)
	return html, nil
}

// filterByPeriod фильтрует историю принтеров по периоду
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
		var filteredHistory []storage.Snapshot
		for _, s := range p.History {
			if s.Date.After(cutoff) {
				filteredHistory = append(filteredHistory, s)
			}
		}
		p.History = filteredHistory
		filtered = append(filtered, p)
	}

	return filtered
}

// buildHTML собирает полный HTML-документ
func buildHTML(printers []storage.Printer, config ReportConfig) string {
	translations := getTranslations(config.Language)

	var sb strings.Builder

	// DOCTYPE и head
	sb.WriteString("<!DOCTYPE html>\n<html lang=\"")
	sb.WriteString(config.Language)
	sb.WriteString("\">\n<head>\n")
	sb.WriteString("  <meta charset=\"UTF-8\">\n")
	sb.WriteString("  <meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\">\n")
	sb.WriteString("  <title>Kyocera PageCount - ")
	sb.WriteString(translations["report_title"])
	sb.WriteString("</title>\n")
	sb.WriteString("  <style>\n")
	sb.WriteString(getCSS(config.Theme))
	sb.WriteString("  </style>\n")
	sb.WriteString("</head>\n<body>\n")

	// Header
	sb.WriteString("  <header>\n")
	sb.WriteString("    <h1>Kyocera PageCount</h1>\n")
	sb.WriteString("    <p class=\"subtitle\">")
	sb.WriteString(translations["report_subtitle"])
	sb.WriteString("</p>\n")
	sb.WriteString("    <p class=\"generated\">")
	sb.WriteString(fmt.Sprintf(translations["generated_at"], time.Now().Format("02.01.2006 15:04")))
	sb.WriteString("</p>\n")
	sb.WriteString("  </header>\n\n")

	// Summary
	sb.WriteString("  <section class=\"summary\">\n")
	sb.WriteString("    <h2>")
	sb.WriteString(translations["summary"])
	sb.WriteString("</h2>\n")
	sb.WriteString("    <div class=\"stats\">\n")
	sb.WriteString(fmt.Sprintf("      <div class=\"stat\"><span class=\"stat-value\">%d</span><span class=\"stat-label\">%s</span></div>\n",
		len(printers), translations["total_printers"]))

	totalPages := 0
	for _, p := range printers {
		if len(p.History) > 0 {
			totalPages += p.History[len(p.History)-1].Count
		}
	}
	sb.WriteString(fmt.Sprintf("      <div class=\"stat\"><span class=\"stat-value\">%s</span><span class=\"stat-label\">%s</span></div>\n",
		formatNumber(totalPages), translations["total_pages"]))
	sb.WriteString("    </div>\n")
	sb.WriteString("  </section>\n\n")

	// Printers table
	sb.WriteString("  <section class=\"printers\">\n")
	sb.WriteString("    <h2>")
	sb.WriteString(translations["printers_list"])
	sb.WriteString("</h2>\n")
	sb.WriteString("    <table>\n")
	sb.WriteString("      <thead>\n")
	sb.WriteString("        <tr>\n")
	sb.WriteString("          <th>#</th>\n")
	sb.WriteString("          <th>")
	sb.WriteString(translations["col_name"])
	sb.WriteString("</th>\n")
	sb.WriteString("          <th>IP</th>\n")
	sb.WriteString("          <th>")
	sb.WriteString(translations["col_model"])
	sb.WriteString("</th>\n")
	sb.WriteString("          <th>")
	sb.WriteString(translations["col_current"])
	sb.WriteString("</th>\n")
	sb.WriteString("          <th>")
	sb.WriteString(translations["col_delta"])
	sb.WriteString("</th>\n")
	sb.WriteString("          <th>")
	sb.WriteString(translations["col_last_poll"])
	sb.WriteString("</th>\n")
	sb.WriteString("          <th>")
	sb.WriteString(translations["col_comment"])
	sb.WriteString("</th>\n")
	sb.WriteString("        </tr>\n")
	sb.WriteString("      </thead>\n")
	sb.WriteString("      <tbody>\n")

	for i, p := range printers {
		rowClass := getRowClass(p)
		currentCount := 0
		delta := 0
		lastPoll := ""

		if len(p.History) > 0 {
			currentCount = p.History[len(p.History)-1].Count
			if len(p.History) > 1 {
				prevCount := p.History[len(p.History)-2].Count
				delta = currentCount - prevCount
			}
			lastPoll = p.History[len(p.History)-1].Date.Format("02.01.2006 15:04")
		}

		sb.WriteString(fmt.Sprintf("        <tr class=\"%s\">\n", rowClass))
		sb.WriteString(fmt.Sprintf("          <td>%d</td>\n", i+1))
		sb.WriteString(fmt.Sprintf("          <td>%s</td>\n", escapeHTML(p.Name)))
		sb.WriteString(fmt.Sprintf("          <td>%s</td>\n", p.IP))
		sb.WriteString(fmt.Sprintf("          <td>%s</td>\n", escapeHTML(p.Model)))
		sb.WriteString(fmt.Sprintf("          <td class=\"count\">%s</td>\n", formatNumber(currentCount)))
		sb.WriteString(fmt.Sprintf("          <td class=\"delta\">%s</td>\n", formatDelta(delta)))
		sb.WriteString(fmt.Sprintf("          <td>%s</td>\n", escapeHTML(p.Comment)))
		sb.WriteString(fmt.Sprintf("          <td>%s</td>\n", lastPoll))
		sb.WriteString("        </tr>\n")
	}

	sb.WriteString("      </tbody>\n")
	sb.WriteString("    </table>\n")
	sb.WriteString("  </section>\n\n")

	// Footer с дисклеймером
	sb.WriteString("  <footer>\n")
	sb.WriteString("    <p class=\"disclaimer\">")
	sb.WriteString(translations["disclaimer"])
	sb.WriteString("</p>\n")
	sb.WriteString("    <p class=\"license\">Licensed under GNU GPLv3</p>\n")
	sb.WriteString("  </footer>\n")

	sb.WriteString("</body>\n</html>")

	return sb.String()
}

// getRowClass возвращает CSS-класс строки в зависимости от порогов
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

// formatNumber форматирует число с разделителями тысяч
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

// formatDelta форматирует дельту
func formatDelta(delta int) string {
	if delta == 0 {
		return "—"
	}
	if delta > 0 {
		return fmt.Sprintf("+%s", formatNumber(delta))
	}
	// Для отрицательных — без разделителей (числа маленькие)
	return fmt.Sprintf("%d", delta)
}

// escapeHTML экранирует HTML-символы
func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}

// getCSS возвращает CSS-стили для темы
func getCSS(theme string) string {
	baseCSS := `
    * {
      margin: 0;
      padding: 0;
      box-sizing: border-box;
    }
    body {
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
      line-height: 1.6;
      padding: 20px;
    }
    header {
      margin-bottom: 30px;
      padding-bottom: 20px;
      border-bottom: 2px solid #333;
    }
    h1 {
      font-size: 2em;
      margin-bottom: 10px;
    }
    .subtitle {
      color: #666;
      font-size: 1.1em;
    }
    .generated {
      color: #999;
      font-size: 0.9em;
      margin-top: 10px;
    }
    .summary {
      margin-bottom: 30px;
    }
    .stats {
      display: flex;
      gap: 30px;
      margin-top: 15px;
    }
    .stat {
      display: flex;
      flex-direction: column;
    }
    .stat-value {
      font-size: 2em;
      font-weight: bold;
    }
    .stat-label {
      color: #666;
      font-size: 0.9em;
    }
    table {
      width: 100%;
      border-collapse: collapse;
      margin-top: 15px;
    }
    th, td {
      padding: 12px;
      text-align: left;
      border-bottom: 1px solid #ddd;
    }
    th {
      background: #f5f5f5;
      font-weight: 600;
    }
    .count {
      font-weight: bold;
      font-size: 1.1em;
    }
    .delta {
      color: #0066cc;
    }
    .warning {
      background: #fff3cd;
    }
    .critical {
      background: #f8d7da;
    }
    footer {
      margin-top: 40px;
      padding-top: 20px;
      border-top: 1px solid #ddd;
      font-size: 0.85em;
      color: #999;
    }
    .disclaimer {
      font-style: italic;
      margin-bottom: 10px;
    }
  `

	if theme == "dark" {
		baseCSS += `
    body {
      background: #1e1e1e;
      color: #e0e0e0;
    }
    header {
      border-bottom-color: #e0e0e0;
    }
    .subtitle, .stat-label {
      color: #aaa;
    }
    th {
      background: #2d2d2d;
    }
    td {
      border-bottom-color: #444;
    }
    .warning {
      background: #5c4a1e;
    }
    .critical {
      background: #5c1e1e;
    }
    footer {
      border-top-color: #444;
    }
  `
	}

	// CSS для печати
	baseCSS += `
    @media print {
      body {
        padding: 0;
        background: white;
        color: black;
      }
      header {
        border-bottom-color: black;
      }
      .warning, .critical {
        background: white;
      }
      .warning td:first-child,
      .critical td:first-child {
        border-left: 4px solid;
      }
      .warning td:first-child {
        border-left-color: orange;
      }
      .critical td:first-child {
        border-left-color: red;
      }
      footer {
        border-top-color: black;
      }
    }
  `

	return baseCSS
}

// getTranslations возвращает переводы для отчёта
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
			"col_delta":       "Delta",
			"col_last_poll":   "Last poll",
			"disclaimer":      "Kyocera PageCount is an independent project. Kyocera® is a registered trademark of Kyocera Corporation.",
			"col_comment":     "Comment",
		}
	}

	// Русский по умолчанию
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
		"col_delta":       "Дельта",
		"col_last_poll":   "Последний опрос",
		"disclaimer":      "Kyocera PageCount — независимый проект. Kyocera® является зарегистрированной торговой маркой Kyocera Corporation.",
		"col_comment":     "Комментарий",
	}
}
