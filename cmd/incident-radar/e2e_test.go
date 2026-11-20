package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestE2E(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "incident-radar")
	//nolint:gosec // Запуск безопасного бинарника из TempDir
	buildCmd := exec.CommandContext(context.Background(), "go", "build", "-o", binPath, ".")
	if err := buildCmd.Run(); err != nil {
		t.Fatalf("Не удалось собрать бинарник: %v", err)
	}

	logFile := filepath.Join(dir, "test.log")
	content := `93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /test HTTP/1.1" 200 100 "-" "curl"` + "\n"
	if err := os.WriteFile(logFile, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	outFile := filepath.Join(dir, "report.json")
	//nolint:gosec // Запуск безопасного бинарника из TempDir
	cmd := exec.CommandContext(context.Background(), binPath, "-p", logFile, "-f", "json", "-o", outFile)
	if err := cmd.Run(); err != nil {
		t.Fatalf("Ожидался успешный запуск, получена ошибка: %v", err)
	}

	//nolint:gosec // Чтение из TempDir
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatal("Отчет не был создан")
	}
	if !strings.Contains(string(data), `"totalRequestsCount": 1`) {
		t.Fatalf("JSON отчет не содержит нужных данных: %s", string(data))
	}

	//nolint:gosec // Запуск безопасного бинарника из TempDir
	cmd = exec.CommandContext(context.Background(), binPath, "-p", logFile, "-f", "json", "-o", outFile)
	err = cmd.Run()
	if err == nil {
		t.Fatal("Ожидалась ошибка при перезаписи, но программа завершилась успешно")
	}

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 2 {
		t.Fatalf("Ожидался код выхода 2, получен: %v", err)
	}
}

func TestE2E_Markdown(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "incident-radar")
	//nolint:gosec // Запуск безопасного бинарника из TempDir
	_ = exec.CommandContext(context.Background(), "go", "build", "-o", binPath, ".").Run()

	logFile := filepath.Join(dir, "test.log")
	_ = os.WriteFile(logFile, []byte(`93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /test HTTP/1.1" 200 100 "-" "curl"`+"\n"), 0o600)

	outFile := filepath.Join(dir, "report.md")
	//nolint:gosec // Запуск безопасного бинарника из TempDir
	cmd := exec.CommandContext(context.Background(), binPath, "-p", logFile, "-f", "markdown", "-o", outFile)
	if err := cmd.Run(); err != nil {
		t.Fatalf("Ожидался успешный запуск, получена ошибка: %v", err)
	}

	//nolint:gosec // Чтение из TempDir
	data, _ := os.ReadFile(outFile)
	if !strings.Contains(string(data), "# Incident Radar Report") || !strings.Contains(string(data), "## Top Resources") {
		t.Fatal("Markdown отчет не содержит нужных заголовков")
	}
}

func TestE2E_AsciiDoc(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "incident-radar")
	//nolint:gosec // Запуск безопасного бинарника из TempDir
	_ = exec.CommandContext(context.Background(), "go", "build", "-o", binPath, ".").Run()

	logFile := filepath.Join(dir, "test.log")
	_ = os.WriteFile(logFile, []byte(`93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /test HTTP/1.1" 200 100 "-" "curl"`+"\n"), 0o600)

	outFile := filepath.Join(dir, "report.adoc")
	//nolint:gosec // Запуск безопасного бинарника из TempDir
	cmd := exec.CommandContext(context.Background(), binPath, "-p", logFile, "-f", "asciidoc", "-o", outFile)
	if err := cmd.Run(); err != nil {
		t.Fatalf("Ожидался успешный запуск, получена ошибка: %v", err)
	}

	//nolint:gosec // Чтение из TempDir
	data, _ := os.ReadFile(outFile)
	if !strings.Contains(string(data), "= Incident Radar Report") || !strings.Contains(string(data), "== Top Resources") {
		t.Fatal("AsciiDoc отчет не содержит нужных заголовков")
	}
}
