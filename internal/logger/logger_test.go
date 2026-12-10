package logger

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInit(t *testing.T) {
	tmpDir := t.TempDir()
	logPath := filepath.Join(tmpDir, "test.log")

	Init(logPath)
	// t.Cleanup регистрирует Close ПОСЛЕ t.TempDir(),
	// значит по LIFO он выполнится ПЕРВЫМ — файл закроется
	// до попытки удалить temp-директорию.
	t.Cleanup(Close)

	// Проверяем, что файл создан
	if _, err := os.Stat(logPath); os.IsNotExist(err) {
		t.Errorf("файл логов не создан по пути %s", logPath)
	}

	// Пишем сообщение
	Info("тестовое сообщение", "key", "value")

	// Проверяем, что файл не пустой
	info, err := os.Stat(logPath)
	if err != nil {
		t.Fatalf("ошибка stat: %v", err)
	}
	if info.Size() == 0 {
		t.Error("файл логов пустой, хотя должно быть сообщение")
	}
}

func TestGetLogger(t *testing.T) {
	l := GetLogger()
	if l == nil {
		t.Error("GetLogger() вернул nil")
	}
}

func TestLogFunctions(t *testing.T) {
	// Просто проверяем, что функции не паникуют
	Info("info message")
	Warn("warn message")
	Error("error message")
	Debug("debug message")
}

func TestCloseAllowsReinit(t *testing.T) {
	tmpDir1 := t.TempDir()
	logPath1 := filepath.Join(tmpDir1, "test1.log")
	Init(logPath1)
	Info("first init")
	Close()

	// После Close() можно снова инициализировать
	tmpDir2 := t.TempDir()
	logPath2 := filepath.Join(tmpDir2, "test2.log")
	Init(logPath2)
	t.Cleanup(Close)
	Info("second init")

	// Проверяем, что оба файла созданы
	if _, err := os.Stat(logPath1); os.IsNotExist(err) {
		t.Error("первый файл логов не создан")
	}
	if _, err := os.Stat(logPath2); os.IsNotExist(err) {
		t.Error("второй файл логов не создан")
	}
}
