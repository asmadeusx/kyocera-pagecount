package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewStore(t *testing.T) {
	// Создаём временную папку для тестов
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")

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

	// Проверяем, что конфиг пустой
	if len(store.GetPrinters()) != 0 {
		t.Errorf("ожидалось 0 принтеров, получено %d", len(store.GetPrinters()))
	}

	// Проверяем настройки по умолчанию
	settings := store.GetSettings()
	if settings.DefaultCommunity != "public" {
		t.Errorf("ожидалось 'public', получено '%s'", settings.DefaultCommunity)
	}
	if settings.DefaultTimeout != 2 {
		t.Errorf("ожидалось 2, получено %d", settings.DefaultTimeout)
	}
}

func TestAddPrinter(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")

	store := &Store{
		configPath: configPath,
		config: AppConfig{
			Settings: AppSettings{
				DefaultCommunity: "public",
				DefaultTimeout:   2,
			},
			Printers: []Printer{},
		},
	}

	// Добавляем принтер
	p := Printer{
		IP:    "192.168.1.100",
		Name:  "Test Printer",
		Model: "Kyocera ECOSYS M2040dn",
	}

	if err := store.AddPrinter(p); err != nil {
		t.Fatalf("ошибка добавления принтера: %v", err)
	}

	// Проверяем, что принтер добавлен
	printers := store.GetPrinters()
	if len(printers) != 1 {
		t.Fatalf("ожидалось 1 принтер, получено %d", len(printers))
	}

	if printers[0].IP != "192.168.1.100" {
		t.Errorf("ожидалось IP 192.168.1.100, получено %s", printers[0].IP)
	}

	// Проверяем, что community установлен по умолчанию
	if printers[0].Community != "public" {
		t.Errorf("ожидалось community 'public', получено '%s'", printers[0].Community)
	}
}

func TestAddPrinterDuplicate(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")

	store := &Store{
		configPath: configPath,
		config: AppConfig{
			Settings: AppSettings{
				DefaultCommunity: "public",
				DefaultTimeout:   2,
			},
			Printers: []Printer{},
		},
	}

	p := Printer{IP: "192.168.1.100", Name: "Test"}
	store.AddPrinter(p)

	// Пытаемся добавить дубликат
	err := store.AddPrinter(p)
	if err == nil {
		t.Error("ожидалась ошибка дубликата, но её не было")
	}
}

func TestRemovePrinter(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")

	store := &Store{
		configPath: configPath,
		config: AppConfig{
			Settings: AppSettings{
				DefaultCommunity: "public",
				DefaultTimeout:   2,
			},
			Printers: []Printer{},
		},
	}

	p := Printer{IP: "192.168.1.100", Name: "Test"}
	store.AddPrinter(p)

	// Удаляем принтер
	if err := store.RemovePrinter("192.168.1.100"); err != nil {
		t.Fatalf("ошибка удаления принтера: %v", err)
	}

	// Проверяем, что принтер удалён
	if len(store.GetPrinters()) != 0 {
		t.Errorf("ожидалось 0 принтеров, получено %d", len(store.GetPrinters()))
	}
}

func TestAddSnapshot(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")

	store := &Store{
		configPath: configPath,
		config: AppConfig{
			Settings: AppSettings{
				DefaultCommunity: "public",
				DefaultTimeout:   2,
			},
			Printers: []Printer{},
		},
	}

	p := Printer{IP: "192.168.1.100", Name: "Test"}
	store.AddPrinter(p)

	// Добавляем снимки
	store.AddSnapshot("192.168.1.100", 1000)
	store.AddSnapshot("192.168.1.100", 1500)

	// Проверяем дельту
	deltas, err := store.GetPrinterDeltas("192.168.1.100", 5)
	if err != nil {
		t.Fatalf("ошибка получения дельты: %v", err)
	}
	if len(deltas) != 1 || deltas[0] != 500 {
		t.Errorf("ожидалась дельта [500], получено %v", deltas)
	}
}

func TestExportImport(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")
	exportPath := filepath.Join(tmpDir, "export.json")

	store := &Store{
		configPath: configPath,
		config: AppConfig{
			Settings: AppSettings{
				DefaultCommunity: "public",
				DefaultTimeout:   2,
			},
			Printers: []Printer{},
		},
	}

	p := Printer{IP: "192.168.1.100", Name: "Test"}
	store.AddPrinter(p)

	// Экспортируем
	if err := store.ExportConfig(exportPath); err != nil {
		t.Fatalf("ошибка экспорта: %v", err)
	}

	// Проверяем, что файл создан
	if _, err := os.Stat(exportPath); os.IsNotExist(err) {
		t.Fatal("файл экспорта не создан")
	}
}
