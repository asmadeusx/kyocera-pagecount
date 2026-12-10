package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"sync"
)

//go:embed *.json
var translationsFS embed.FS

var (
	mu           sync.RWMutex
	currentLang  = "ru"
	translations = map[string]map[string]string{
		"ru": {},
		"en": {},
	}
)

func init() {
	// Загружаем переводы при инициализации пакета
	for _, lang := range []string{"ru", "en"} {
		filename := lang + ".json"
		data, err := translationsFS.ReadFile(filename)
		if err != nil {
			// Если файл не найден — оставляем пустой мап (fallback)
			continue
		}
		var t map[string]string
		if err := json.Unmarshal(data, &t); err != nil {
			continue
		}
		translations[lang] = t
	}
}

// SetLanguage устанавливает текущий язык
func SetLanguage(lang string) {
	mu.Lock()
	defer mu.Unlock()
	if lang == "ru" || lang == "en" {
		currentLang = lang
	}
}

// GetLanguage возвращает текущий язык
func GetLanguage() string {
	mu.RLock()
	defer mu.RUnlock()
	return currentLang
}

// T возвращает перевод для ключа.
// Если ключ не найден в текущем языке — ищет в русском (fallback).
// Если и там не найден — возвращает сам ключ.
func T(key string) string {
	mu.RLock()
	defer mu.RUnlock()

	// Сначала ищем в текущем языке
	if val, ok := translations[currentLang][key]; ok {
		return val
	}

	// Fallback на русский (если текущий не русский)
	if currentLang != "ru" {
		if val, ok := translations["ru"][key]; ok {
			return val
		}
	}

	// Fallback: возвращаем сам ключ
	return key
}

// Tf возвращает перевод с форматированием (аналог fmt.Sprintf)
func Tf(key string, args ...interface{}) string {
	return fmt.Sprintf(T(key), args...)
}
