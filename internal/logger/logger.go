package logger

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
)

var (
	mu      sync.Mutex
	once    sync.Once
	logger  *slog.Logger
	logFile *os.File
)

// Init инициализирует логгер с записью в файл.
// Вызывается один раз — повторные вызовы игнорируются (до Close()).
func Init(logPath string) {
	once.Do(func() {
		// Создаём папку, если её нет
		dir := filepath.Dir(logPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
				Level: slog.LevelInfo,
			}))
			logger.Error("Не удалось создать папку для логов", "error", err)
			return
		}

		// Открываем файл в режиме дозаписи
		f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
				Level: slog.LevelInfo,
			}))
			logger.Error("Не удалось открыть файл логов", "error", err)
			return
		}
		logFile = f

		// Множественный вывод: файл + stderr
		multiWriter := io.MultiWriter(f, os.Stderr)

		logger = slog.New(slog.NewTextHandler(multiWriter, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}))
	})
}

// Close освобождает ресурсы логгера (закрывает файл).
// После Close() можно снова вызвать Init() — это полезно в тестах.
func Close() {
	mu.Lock()
	defer mu.Unlock()
	if logFile != nil {
		logFile.Close()
		logFile = nil
	}
	logger = nil
	once = sync.Once{} // сбрасываем, чтобы Init мог выполниться повторно
}

// GetLogger возвращает текущий логгер.
// Если Init не вызывался (или был Close) — создаёт логгер в stderr.
func GetLogger() *slog.Logger {
	mu.Lock()
	defer mu.Unlock()
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}))
	}
	return logger
}

// Info записывает информационное сообщение
func Info(msg string, args ...any) {
	GetLogger().Info(msg, args...)
}

// Warn записывает предупреждение
func Warn(msg string, args ...any) {
	GetLogger().Warn(msg, args...)
}

// Error записывает ошибку
func Error(msg string, args ...any) {
	GetLogger().Error(msg, args...)
}

// Debug записывает отладочное сообщение
func Debug(msg string, args ...any) {
	GetLogger().Debug(msg, args...)
}
