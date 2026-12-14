package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Snapshot — снимок счётчика на определённую дату
type Snapshot struct {
	Date  time.Time `json:"date"`
	Count int       `json:"count"`
	Delta int       `json:"delta"`
}

// ThresholdConfig — настройки порогов уведомлений для принтера
type ThresholdConfig struct {
	Enabled  bool `json:"enabled"`
	Warning  int  `json:"warning"`  // жёлтый порог
	Critical int  `json:"critical"` // красный порог
}

// Printer — структура данных принтера
type Printer struct {
	IP          string          `json:"ip"`
	Name        string          `json:"name"`
	Model       string          `json:"model"`
	NameManual  bool            `json:"name_manual"`  // ← имя введено вручную
	ModelManual bool            `json:"model_manual"` // ← модель введена вручную
	Comment     string          `json:"comment"`      // ← статичный комментарий
	Community   string          `json:"community"`
	Timeout     int             `json:"timeout"`
	Thresholds  ThresholdConfig `json:"thresholds"`
	History     []Snapshot      `json:"history"`
	AddedAt     time.Time       `json:"added_at"`
	LastPoll    *time.Time      `json:"last_poll,omitempty"`
}

// AppSettings — глобальные настройки приложения
type AppSettings struct {
	DefaultCommunity string `json:"default_community"`
	DefaultTimeout   int    `json:"default_timeout"`
	Language         string `json:"Language"` // "ru" или "en"
	Theme            string `json:"Theme"`    // "light" или "dark"
}

// AppConfig — полный конфиг приложения
type AppConfig struct {
	Settings AppSettings `json:"settings"`
	Printers []Printer   `json:"printers"`
}

// Store — менеджер хранилища
type Store struct {
	configPath string
	config     AppConfig
}

// getDefaultConfigPath возвращает путь к конфигу в AppData
func getDefaultConfigPath() (string, error) {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return "", fmt.Errorf("переменная окружения APPDATA не установлена")
	}
	return filepath.Join(appData, "KyoceraPageCount", "config.json"), nil
}

// isPortableMode проверяет, запущено ли приложение в портативном режиме
func isPortableMode() bool {
	// Проверяем наличие файла portable.flag рядом с исполняемым файлом
	exePath, err := os.Executable()
	if err != nil {
		return false
	}
	exeDir := filepath.Dir(exePath)
	flagPath := filepath.Join(exeDir, "portable.flag")
	_, err = os.Stat(flagPath)
	return err == nil
}

// getPortableConfigPath возвращает путь к конфигу в папке с приложением
func getPortableConfigPath() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", err
	}
	exeDir := filepath.Dir(exePath)
	return filepath.Join(exeDir, "config.json"), nil
}

// NewStore создаёт новый Store с автоматическим определением пути
func NewStore() (*Store, error) {
	var configPath string
	var err error

	if isPortableMode() {
		configPath, err = getPortableConfigPath()
	} else {
		configPath, err = getDefaultConfigPath()
	}

	if err != nil {
		return nil, fmt.Errorf("ошибка определения пути к конфигу: %w", err)
	}

	store := &Store{
		configPath: configPath,
		config: AppConfig{
			Settings: AppSettings{
				DefaultCommunity: "public",
				DefaultTimeout:   2,
				Language:         "ru",
				Theme:            "light",
			},
			Printers: []Printer{},
		},
	}

	// Пытаемся загрузить существующий конфиг
	if err := store.Load(); err != nil {
		// Если файл не найден — это нормально, создадим при первом сохранении
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("ошибка загрузки конфига: %w", err)
		}
	}

	return store, nil
}

// Load загружает конфиг из файла
func (s *Store) Load() error {
	data, err := os.ReadFile(s.configPath)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(data, &s.config); err != nil {
		return fmt.Errorf("ошибка парсинга JSON: %w", err)
	}

	return nil
}

// Save сохраняет конфиг в файл
func (s *Store) Save() error {
	// Создаём папку, если её нет
	dir := filepath.Dir(s.configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("ошибка создания папки %s: %w", dir, err)
	}

	data, err := json.MarshalIndent(s.config, "", "  ")
	if err != nil {
		return fmt.Errorf("ошибка сериализации JSON: %w", err)
	}

	if err := os.WriteFile(s.configPath, data, 0644); err != nil {
		return fmt.Errorf("ошибка записи файла: %w", err)
	}

	return nil
}

// GetConfig возвращает текущий конфиг
func (s *Store) GetConfig() AppConfig {
	return s.config
}

// GetPrinters возвращает список принтеров
func (s *Store) GetPrinters() []Printer {
	return s.config.Printers
}

// GetSettings возвращает настройки
func (s *Store) GetSettings() AppSettings {
	return s.config.Settings
}

// AddPrinter добавляет новый принтер
func (s *Store) AddPrinter(p Printer) error {
	// Проверка на дубликат IP
	for _, existing := range s.config.Printers {
		if existing.IP == p.IP {
			return fmt.Errorf("принтер с IP %s уже существует", p.IP)
		}
	}

	// Устанавливаем значения по умолчанию
	if p.Community == "" {
		p.Community = s.config.Settings.DefaultCommunity
	}
	if p.Timeout == 0 {
		p.Timeout = s.config.Settings.DefaultTimeout
	}
	if p.Thresholds.Warning == 0 {
		p.Thresholds.Warning = 50000
	}
	if p.Thresholds.Critical == 0 {
		p.Thresholds.Critical = 100000
	}

	p.AddedAt = time.Now()
	s.config.Printers = append(s.config.Printers, p)

	return s.Save()
}

// UpdatePrinter обновляет существующий принтер
func (s *Store) UpdatePrinter(ip string, p Printer) error {
	for i, existing := range s.config.Printers {
		if existing.IP == ip {
			s.config.Printers[i] = p
			return s.Save()
		}
	}
	return fmt.Errorf("принтер с IP %s не найден", ip)
}

// RemovePrinter удаляет принтер по IP
func (s *Store) RemovePrinter(ip string) error {
	for i, existing := range s.config.Printers {
		if existing.IP == ip {
			s.config.Printers = append(s.config.Printers[:i], s.config.Printers[i+1:]...)
			return s.Save()
		}
	}
	return fmt.Errorf("принтер с IP %s не найден", ip)
}

// AddSnapshot добавляет снимок счётчика для принтера
func (s *Store) AddSnapshot(ip string, count int) error {
	for i, p := range s.config.Printers {
		if p.IP == ip {
			// Вычисляем дельту
			delta := 0
			if len(p.History) > 0 {
				lastCount := p.History[len(p.History)-1].Count
				delta = count - lastCount
			}

			snapshot := Snapshot{
				Date:  time.Now(),
				Count: count,
				Delta: delta,
			}
			s.config.Printers[i].History = append(s.config.Printers[i].History, snapshot)
			now := time.Now()
			s.config.Printers[i].LastPoll = &now
			return s.Save()
		}
	}
	return fmt.Errorf("принтер с IP %s не найден", ip)
}

// GetPrinterDeltas возвращает последние N дельт для принтера
func (s *Store) GetPrinterDeltas(ip string, count int) ([]int, error) {
	for _, p := range s.config.Printers {
		if p.IP == ip {
			if len(p.History) < 2 {
				return []int{}, nil
			}

			var deltas []int
			// Берём последние count дельт (пропуская первый снимок, у него дельта=0)
			for i := len(p.History) - 1; i > 0 && len(deltas) < count; i-- {
				deltas = append([]int{p.History[i].Delta}, deltas...)
			}
			return deltas, nil
		}
	}
	return nil, fmt.Errorf("принтер с IP %s не найден", ip)
}

// UpdateSettings обновляет настройки
func (s *Store) UpdateSettings(settings AppSettings) error {
	s.config.Settings = settings
	return s.Save()
}

// ExportConfig экспортирует конфиг в указанный файл
func (s *Store) ExportConfig(path string) error {
	data, err := json.MarshalIndent(s.config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// ImportConfig импортирует конфиг из файла
func (s *Store) ImportConfig(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var imported AppConfig
	if err := json.Unmarshal(data, &imported); err != nil {
		return err
	}

	s.config = imported
	return s.Save()
}
