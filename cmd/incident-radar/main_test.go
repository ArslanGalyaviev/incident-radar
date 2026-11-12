package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func createTempLogFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	err := os.WriteFile(path, []byte(content), 0o600)
	if err != nil {
		t.Fatalf("Не удалось создать временный файл: %v", err)
	}
	return path
}

func TestRun_NoPath(t *testing.T) {
	exitCode := run([]string{})
	if exitCode != 2 {
		t.Errorf("Ожидался код 2, получен %d", exitCode)
	}
}

func TestRun_UnknownFormat(t *testing.T) {
	exitCode := run([]string{"-p", "kek.log", "-f", "xml"})
	if exitCode != 2 {
		t.Errorf("Ожидался код 2, получен %d", exitCode)
	}
}

func TestRun_InvalidDates(t *testing.T) {
	exitCode := run([]string{"-p", "kek.log", "-f", "json", "--from", "2026-10-11", "--to", "2026-10-10"})
	if exitCode != 2 {
		t.Errorf("Ожидался код 2, получен %d", exitCode)
	}
}

func TestRun_File(t *testing.T) {
	dir := t.TempDir()
	content := "line1\nline2\nline3\n"
	tmpFile := createTempLogFile(t, dir, "test.log", content)

	exitCode := run([]string{"-p", tmpFile, "-f", "json"})
	if exitCode != 0 {
		t.Errorf("Ожидался код 0, получен %d", exitCode)
	}
}

func TestRun_Glob(t *testing.T) {
	dir := t.TempDir()
	createTempLogFile(t, dir, "a.log", "line1\n")
	createTempLogFile(t, dir, "b.txt", "line1\nline2\n")

	globPattern := filepath.Join(dir, "*")

	exitCode := run([]string{"-p", globPattern, "-f", "json"})
	if exitCode != 0 {
		t.Errorf("Ожидался код 0, получен %d", exitCode)
	}
}

func TestRun_URL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("fake log line1\n fake log line2\n"))
	}))
	defer server.Close()

	exitCode := run([]string{"-p", server.URL, "-f", "json"})
	if exitCode != 0 {
		t.Errorf("Ожидался код 0, получен %d", exitCode)
	}
}

func TestRun_UnavailableURL(t *testing.T) {
	exitCode := run([]string{"-p", "http://127.0.0.1:59999/nonexistent", "-f", "json"})
	if exitCode != 2 {
		t.Errorf("Ожидался код 2, получен %d", exitCode)
	}
}

func TestRun_UnsupportedExtension(t *testing.T) {
	dir := t.TempDir()
	tmpFile := createTempLogFile(t, dir, "data.csv", "some,csv,data\n")

	exitCode := run([]string{"-p", tmpFile, "-f", "json"})
	if exitCode != 2 {
		t.Errorf("Ожидался код 2, получен %d", exitCode)
	}
}

func TestRun_FileNotFound(t *testing.T) {
	exitCode := run([]string{"-p", "does-not-exist-file.log", "-f", "json"})
	if exitCode != 2 {
		t.Errorf("Ожидался код 2, получен %d", exitCode)
	}
}

func TestRun_HTTP404(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	exitCode := run([]string{"-p", server.URL, "-f", "json"})
	if exitCode != 2 {
		t.Errorf("Ожидался код 2, получен %d", exitCode)
	}
}
