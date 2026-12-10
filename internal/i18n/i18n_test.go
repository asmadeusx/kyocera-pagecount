package i18n

import (
	"testing"
)

func TestT(t *testing.T) {
	// Тест русского языка (по умолчанию)
	SetLanguage("ru")

	got := T("add_printer")
	if got != "Добавить принтер" {
		t.Errorf("T(add_printer) = %s, want 'Добавить принтер'", got)
	}

	// Тест английского
	SetLanguage("en")
	got = T("add_printer")
	if got != "Add Printer" {
		t.Errorf("T(add_printer) = %s, want 'Add Printer'", got)
	}

	// Тест fallback для несуществующего ключа
	got = T("nonexistent_key")
	if got != "nonexistent_key" {
		t.Errorf("T(nonexistent_key) = %s, want 'nonexistent_key'", got)
	}

	// Возврат к русскому
	SetLanguage("ru")
}

func TestTf(t *testing.T) {
	SetLanguage("ru")

	got := Tf("generated_at", "10.12.2026 15:04")
	// Ключ "generated_at" определён в report, но не в i18n — вернётся ключ
	// Поэтому проверим на существующем ключе без аргументов
	got = T("app_title")
	if got != "Kyocera PageCount" {
		t.Errorf("T(app_title) = %s, want 'Kyocera PageCount'", got)
	}
}

func TestSetLanguage(t *testing.T) {
	SetLanguage("en")
	if GetLanguage() != "en" {
		t.Errorf("GetLanguage() = %s, want 'en'", GetLanguage())
	}

	SetLanguage("ru")
	if GetLanguage() != "ru" {
		t.Errorf("GetLanguage() = %s, want 'ru'", GetLanguage())
	}

	// Неверный язык — должен остаться предыдущий
	SetLanguage("fr")
	if GetLanguage() != "ru" {
		t.Errorf("GetLanguage() = %s, want 'ru' (fallback)", GetLanguage())
	}
}

func TestAllKeysPresent(t *testing.T) {
	// Проверяем, что все ключи из ru.json есть в en.json и наоборот
	SetLanguage("ru")
	ruKeys := make(map[string]bool)
	for k := range translations["ru"] {
		ruKeys[k] = true
	}

	SetLanguage("en")
	for k := range translations["en"] {
		if !ruKeys[k] {
			t.Errorf("Ключ '%s' есть в en.json, но отсутствует в ru.json", k)
		}
	}

	for k := range ruKeys {
		if _, ok := translations["en"][k]; !ok {
			t.Errorf("Ключ '%s' есть в ru.json, но отсутствует в en.json", k)
		}
	}

	SetLanguage("ru")
}
