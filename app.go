package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/asmadeusx/kyocera-pagecount/internal/i18n"
	"github.com/asmadeusx/kyocera-pagecount/internal/logger"
	"github.com/asmadeusx/kyocera-pagecount/internal/report"
	"github.com/asmadeusx/kyocera-pagecount/internal/snmp"
	"github.com/asmadeusx/kyocera-pagecount/internal/storage"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// PrinterDTO — плоская структура для передачи в JS (без time.Time)
type PrinterDTO struct {
	IP           string `json:"ip"`
	Name         string `json:"name"`
	Model        string `json:"model"`
	NameManual   bool   `json:"name_manual"`
	ModelManual  bool   `json:"model_manual"`
	Comment      string `json:"comment"`
	Community    string `json:"community"`
	Timeout      int    `json:"timeout"`
	PageCount    int    `json:"page_count"`
	Deltas       []int  `json:"deltas"` // ← было Delta int, стало Deltas []int
	Status       string `json:"status"`
	StatusMsg    string `json:"status_msg"`
	LastPoll     string `json:"last_poll"`
	Warning      int    `json:"warning"`
	Critical     int    `json:"critical"`
	ThresholdsOn bool   `json:"thresholds_enabled"`
}

// AppSettingsDTO — настройки для JS
type AppSettingsDTO struct {
	DefaultCommunity string `json:"default_community"`
	DefaultTimeout   int    `json:"default_timeout"`
	Language         string `json:"language"`
	Theme            string `json:"theme"`
}

// PrinterUpdateDTO — DTO для обновления принтера (без time.Time, чтобы Wails не ругался)
type PrinterUpdateDTO struct {
	IP          string `json:"ip"`
	Name        string `json:"name"`
	Model       string `json:"model"`
	NameManual  bool   `json:"name_manual"`
	ModelManual bool   `json:"model_manual"`
	Comment     string `json:"comment"`
	Community   string `json:"community"`
	Timeout     int    `json:"timeout"`
	Enabled     bool   `json:"thresholds_enabled"`
	Warning     int    `json:"warning"`
	Critical    int    `json:"critical"`
}

// PrinterLookupResult — результат автопоиска принтера по IP
type PrinterLookupResult struct {
	Name      string `json:"name"`
	Model     string `json:"model"`
	PageCount int    `json:"page_count"`
	Error     string `json:"error,omitempty"`
}

// App — главное приложение Wails
type App struct {
	ctx   context.Context
	store *storage.Store
}

// NewApp создаёт новый экземпляр App
func NewApp() *App {
	return &App{}
}

// startup вызывается при запуске приложения
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Инициализация логгера
	logPath := getLogPath()
	logger.Init(logPath)
	logger.Info("Приложение запущено", "version", "v0.3.0")

	// Инициализация хранилища
	store, err := storage.NewStore()
	if err != nil {
		logger.Error("Ошибка инициализации хранилища", "error", err)
		runtime.MessageDialog(ctx, runtime.MessageDialogOptions{
			Type:    runtime.ErrorDialog,
			Title:   "Ошибка",
			Message: fmt.Sprintf("Не удалось инициализировать хранилище:\n%v", err),
		})
		return
	}
	a.store = store

	// Устанавливаем язык из настроек
	i18n.SetLanguage(store.GetSettings().Language)

	logger.Info("Хранилище загружено", "printers", len(store.GetPrinters()))
}

// shutdown вызывается при завершении
func (a *App) shutdown(ctx context.Context) {
	logger.Info("Приложение завершено")
	logger.Close()
}

// ==================== ПРИНТЕРЫ ====================

// GetPrinters возвращает список всех принтеров
func (a *App) GetPrinters() []PrinterDTO {
	printers := a.store.GetPrinters()
	result := make([]PrinterDTO, 0, len(printers))
	for _, p := range printers {
		result = append(result, a.toDTO(p, "pending", "")) // было: a.toDTO(p, "", "")
	}
	return result
}

// AddPrinter добавляет новый принтер (через DTO, чтобы пороги сохранялись)
func (a *App) AddPrinter(dto PrinterUpdateDTO) error {
	if err := snmp.ValidateIP(dto.IP); err != nil {
		return err
	}

	p := storage.Printer{
		IP:        dto.IP,
		Name:      dto.Name,
		Model:     dto.Model,
		Community: dto.Community,
		Timeout:   dto.Timeout,
		Thresholds: storage.ThresholdConfig{
			Enabled:  dto.Enabled,
			Warning:  dto.Warning,
			Critical: dto.Critical,
		},
		NameManual:  dto.NameManual,
		ModelManual: dto.ModelManual,
		Comment:     dto.Comment,
	}

	if err := a.store.AddPrinter(p); err != nil {
		return err
	}

	logger.Info("Принтер добавлен", "ip", dto.IP, "name", dto.Name)
	return nil
}

// RemovePrinter удаляет принтер по IP
func (a *App) RemovePrinter(ip string) error {
	if err := a.store.RemovePrinter(ip); err != nil {
		return err
	}
	logger.Info("Принтер удалён", "ip", ip)
	return nil
}

// UpdatePrinter обновляет существующий принтер (принимает DTO без time.Time)
func (a *App) UpdatePrinter(oldIP string, dto PrinterUpdateDTO) error {
	// Находим текущий принтер, чтобы сохранить историю
	var existing *storage.Printer
	for i := range a.store.GetPrinters() {
		if a.store.GetPrinters()[i].IP == oldIP {
			existing = &a.store.GetPrinters()[i]
			break
		}
	}
	if existing == nil {
		return fmt.Errorf("принтер с IP %s не найден", oldIP)
	}

	// Собираем новый принтер, сохраняя историю
	p := storage.Printer{
		IP:        dto.IP,
		Name:      dto.Name,
		Model:     dto.Model,
		Community: dto.Community,
		Timeout:   dto.Timeout,
		History:   existing.History, // сохраняем историю
		AddedAt:   existing.AddedAt,
		Thresholds: storage.ThresholdConfig{
			Enabled:  dto.Enabled,
			Warning:  dto.Warning,
			Critical: dto.Critical,
		},
		NameManual:  dto.NameManual,
		ModelManual: dto.ModelManual,
		Comment:     dto.Comment,
	}

	return a.store.UpdatePrinter(oldIP, p)
}

// LookupPrinter делает SNMP-опрос и возвращает имя/модель/счётчик для формы добавления
func (a *App) LookupPrinter(ip, community string, timeout int) PrinterLookupResult {
	if err := snmp.ValidateIP(ip); err != nil {
		return PrinterLookupResult{Error: err.Error()}
	}

	info, err := snmp.GetFullInfo(ip, community, timeout)
	if err != nil {
		return PrinterLookupResult{Error: err.Error()}
	}

	return PrinterLookupResult{
		Name:      info.Name,
		Model:     info.Model,
		PageCount: info.PageCount,
	}
}

// PollPrinter опрашивает один принтер и возвращает обновлённые данные
func (a *App) PollPrinter(ip string) PrinterDTO {
	// Находим принтер
	var p *storage.Printer
	printers := a.store.GetPrinters()
	for i := range printers {
		if printers[i].IP == ip {
			p = &printers[i]
			break
		}
	}
	if p == nil {
		return PrinterDTO{Status: "error", StatusMsg: "Принтер не найден"}
	}

	// SNMP опрос
	info, err := snmp.GetFullInfo(p.IP, p.Community, p.Timeout)
	if err != nil {
		logger.Error("Ошибка опроса принтера", "ip", ip, "error", err)
		return a.toDTO(*p, "error", err.Error()) // было: a.toDTO(*p, "offline", err.Error())
	}

	// Обновляем имя и модель из SNMP, только если они НЕ заданы вручную
	changed := false
	if !p.NameManual && info.Name != "" && info.Name != p.IP {
		p.Name = info.Name
		changed = true
	}
	if !p.ModelManual && info.Model != "" && info.Model != "Неизвестная модель" {
		p.Model = info.Model
		changed = true
	}
	if changed {
		a.store.UpdatePrinter(ip, *p)
	}

	// Добавляем снимок
	a.store.AddSnapshot(ip, info.PageCount)
	logger.Info("Принтер опрошен", "ip", ip, "count", info.PageCount)

	// Перечитываем после сохранения
	printers = a.store.GetPrinters()
	for i := range printers {
		if printers[i].IP == ip {
			return a.toDTO(printers[i], "ok", "")
		}
	}
	return PrinterDTO{Status: "error", StatusMsg: "Принтер не найден после обновления"}
}

// PollAll опрашивает все принтеры
func (a *App) PollAll() []PrinterDTO {
	printers := a.store.GetPrinters()
	results := make([]PrinterDTO, 0, len(printers))
	for _, p := range printers {
		dto := a.PollPrinter(p.IP)
		results = append(results, dto)
	}
	return results
}

// ==================== НАСТРОЙКИ ====================

// GetSettings возвращает текущие настройки
func (a *App) GetSettings() AppSettingsDTO {
	s := a.store.GetSettings()
	return AppSettingsDTO{
		DefaultCommunity: s.DefaultCommunity,
		DefaultTimeout:   s.DefaultTimeout,
		Language:         s.Language,
		Theme:            s.Theme,
	}
}

// UpdateSettings обновляет настройки
func (a *App) UpdateSettings(s AppSettingsDTO) error {
	settings := storage.AppSettings{
		DefaultCommunity: s.DefaultCommunity,
		DefaultTimeout:   s.DefaultTimeout,
		Language:         s.Language,
		Theme:            s.Theme,
	}
	if err := a.store.UpdateSettings(settings); err != nil {
		return err
	}
	i18n.SetLanguage(s.Language)
	logger.Info("Настройки обновлены", "language", s.Language, "theme", s.Theme)
	return nil
}

// ==================== ОТЧЁТЫ И ЭКСПОРТ ====================

// ExportHTML генерирует HTML-отчёт и сохраняет его в выбранное пользователем место.
func (a *App) ExportHTML() (string, error) {
	printers := a.store.GetPrinters()
	settings := a.store.GetSettings()

	cfg := report.ReportConfig{
		Language: settings.Language,
		Theme:    settings.Theme,
		Period:   "all",
	}

	html, err := report.GenerateHTMLReport(printers, cfg)
	if err != nil {
		return "", err
	}

	// 1. Диалог выбора места сохранения
	defaultName := fmt.Sprintf("kyocera-pagecount-report-%s.html", time.Now().Format("2006-01-02"))
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Сохранить отчёт",
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{
			{DisplayName: "HTML файлы (*.html)", Pattern: "*.html"},
		},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil // пользователь отменил — не считаем ошибкой
	}

	// 2. Записываем файл
	if err := os.WriteFile(path, []byte(html), 0644); err != nil {
		return "", fmt.Errorf("не удалось записать файл: %w", err)
	}
	logger.Info("HTML-отчёт сохранён", "path", path)

	// 3. Спрашиваем, открыть ли в браузере (нативный диалог)
	answer, err := runtime.MessageDialog(a.ctx, runtime.MessageDialogOptions{
		Type:    runtime.QuestionDialog,
		Title:   "Отчёт сохранён",
		Message: fmt.Sprintf("Отчёт сохранён в:\n%s\n\nОткрыть в браузере?", path),
	})
	if err == nil && answer == "Yes" {
		// Открываем файл через системный обработчик (обход ограничения Wails на file://)
		if err := openFileInBrowser(path); err != nil {
			logger.Error("Не удалось открыть файл в браузере", "error", err, "path", path)
		}
	}

	return path, nil
}

// openFileInBrowser открывает файл в браузере по умолчанию через системный обработчик.
// Используется вместо runtime.BrowserOpenURL, который блокирует file:// схему.
func openFileInBrowser(path string) error {
	cmd := exec.Command("cmd", "/c", "start", "", path)
	return cmd.Start()
}

// ExportConfig открывает диалог сохранения и экспортирует конфиг
func (a *App) ExportConfig() (string, error) {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Экспорт конфигурации",
		DefaultFilename: "kyocera-pagecount-config.json",
		Filters: []runtime.FileFilter{
			{DisplayName: "JSON файлы", Pattern: "*.json"},
		},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil // пользователь отменил
	}

	if err := a.store.ExportConfig(path); err != nil {
		return "", err
	}
	logger.Info("Конфиг экспортирован", "path", path)
	return path, nil
}

// ImportConfig открывает диалог открытия и импортирует конфиг
func (a *App) ImportConfig() error {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Импорт конфигурации",
		Filters: []runtime.FileFilter{
			{DisplayName: "JSON файлы", Pattern: "*.json"},
		},
	})
	if err != nil {
		return err
	}
	if path == "" {
		return nil // пользователь отменил
	}

	if err := a.store.ImportConfig(path); err != nil {
		return err
	}
	logger.Info("Конфиг импортирован", "path", path)
	return nil
}

// ==================== ЛОКАЛИЗАЦИЯ И ТЕМЫ ====================

// GetTranslation возвращает перевод для ключа
func (a *App) GetTranslation(key string) string {
	return i18n.T(key)
}

// SetLanguage устанавливает язык
func (a *App) SetLanguage(lang string) {
	i18n.SetLanguage(lang)
}

// GetTheme возвращает текущую тему
func (a *App) GetTheme() string {
	return a.store.GetSettings().Theme
}

// SetTheme устанавливает тему
func (a *App) SetTheme(theme string) error {
	s := a.store.GetSettings()
	s.Theme = theme
	return a.store.UpdateSettings(s)
}

// ==================== ВСПОМОГАТЕЛЬНЫЕ ====================

func (a *App) toDTO(p storage.Printer, status, statusMsg string) PrinterDTO {
	// Сначала вычисляем значения из истории
	currentCount := 0
	lastPoll := ""
	var deltas []int

	if len(p.History) > 0 {
		last := p.History[len(p.History)-1]
		currentCount = last.Count
		lastPoll = last.Date.Format("02.01.2006 15:04")

		// Последние 5 дельт
		for i := len(p.History) - 1; i > 0 && len(deltas) < 5; i-- {
			deltas = append([]int{p.History[i].Delta}, deltas...)
		}
	}

	return PrinterDTO{
		IP:           p.IP,
		Name:         p.Name,
		Model:        p.Model,
		NameManual:   p.NameManual,
		ModelManual:  p.ModelManual,
		Comment:      p.Comment,
		Community:    p.Community,
		Timeout:      p.Timeout,
		PageCount:    currentCount,
		Deltas:       deltas,
		Status:       status,
		StatusMsg:    statusMsg,
		LastPoll:     lastPoll,
		Warning:      p.Thresholds.Warning,
		Critical:     p.Thresholds.Critical,
		ThresholdsOn: p.Thresholds.Enabled,
	}
}

// getLogPath определяет путь к лог-файлу
func getLogPath() string {
	// Проверяем портативный режим
	exePath, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exePath)
		flagPath := filepath.Join(exeDir, "portable.flag")
		if _, err := os.Stat(flagPath); err == nil {
			return filepath.Join(exeDir, "app.log")
		}
	}

	appData := os.Getenv("APPDATA")
	if appData == "" {
		return "app.log"
	}
	return filepath.Join(appData, "KyoceraPageCount", "app.log")
}
