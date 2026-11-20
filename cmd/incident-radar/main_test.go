package main

import (
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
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
	content := `93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /test HTTP/1.1" 200 100 "-" "curl"`
	tmpFile := createTempLogFile(t, dir, "test.log", content)

	exitCode := run([]string{"-p", tmpFile, "-f", "json"})
	if exitCode != 0 {
		t.Errorf("Ожидался код 0, получен %d", exitCode)
	}
}

func TestRun_Glob(t *testing.T) {
	dir := t.TempDir()
	validLog := `93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /test HTTP/1.1" 200 100 "-" "curl"`
	createTempLogFile(t, dir, "a.log", validLog+"\n")
	createTempLogFile(t, dir, "b.txt", validLog+"\n")

	globPattern := filepath.Join(dir, "*")

	exitCode := run([]string{"-p", globPattern, "-f", "json"})
	if exitCode != 0 {
		t.Errorf("Ожидался код 0, получен %d", exitCode)
	}
}

func TestRun_URL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /test HTTP/1.1" 200 100 "-" "curl"` + "\n"))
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

func TestParseLogLine(t *testing.T) {
	line := `93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /downloads/product_1 HTTP/1.1" 304 0 "-" "Debian APT-HTTP/1.3"`
	record, err := parseLogLine(line)
	if err != nil {
		t.Fatalf("Ошибка парсинга: %v", err)
	}

	if record.IP != "93.180.71.3" {
		t.Errorf("Ожидался IP 93.180.71.3, получен %s", record.IP)
	}
	if record.Resource != "/downloads/product_1" {
		t.Errorf("Ожидался ресурс /downloads/product_1, получен %s", record.Resource)
	}
	if record.Status != 304 || record.Size != 0 {
		t.Errorf("Неверный статус или размер: %d, %d", record.Status, record.Size)
	}
}

func TestProcessReader(t *testing.T) {
	logData := `192.0.2.1 - - [01/Mar/2025:10:00:00 +0000] "GET /a HTTP/1.1" 200 100 "-" "curl"
сломанная строка
192.0.2.3 - - [01/Mar/2025:10:02:00 +0000] "GET /c HTTP/1.1" 404 300 "-" "curl"`

	stats := &Stats{
		StatusCodes: make(map[int]int),
		Resources:   make(map[string]int),
		Protocols:   make(map[string]int),
		Weekdays:    make(map[time.Weekday]int),
	}

	err := processReader(strings.NewReader(logData), stats, time.Time{}, time.Time{})
	if err != nil {
		t.Fatalf("Ошибка: %v", err)
	}

	if stats.ProcessedLines != 3 {
		t.Errorf("Ожидалось 3 прочитанных строки, получено %d", stats.ProcessedLines)
	}
	if stats.MalformedLines != 1 {
		t.Errorf("Ожидалась 1 битая строка, получено %d", stats.MalformedLines)
	}
	if stats.TotalRequests != 2 {
		t.Errorf("Ожидалось 2 валидных запроса, получено %d", stats.TotalRequests)
	}
	if stats.StatusCodes[200] != 1 || stats.StatusCodes[404] != 1 {
		t.Errorf("Неверно посчитаны статусы")
	}
}

func TestP95Calculation(t *testing.T) {
	stats := &Stats{
		Sizes: []int{100, 200, 300, 400, 500},
	}

	sum := 0
	for _, s := range stats.Sizes {
		sum += s
	}
	avg := float64(sum) / float64(len(stats.Sizes))

	sort.Ints(stats.Sizes)
	p95Index := int(math.Ceil(0.95*float64(len(stats.Sizes)))) - 1
	p95 := stats.Sizes[p95Index]

	if avg != 300 {
		t.Errorf("Ожидался average 300, получен %.2f", avg)
	}
	if p95 != 500 {
		t.Errorf("Ожидался p95 500, получен %d", p95)
	}
}

func TestTopResourcesSort(t *testing.T) {
	stats := &Stats{
		Resources: map[string]int{
			"/b": 10,
			"/a": 5,
			"/c": 5,
		},
	}

	type ResourceCount struct {
		Name  string
		Count int
	}
	var resList []ResourceCount
	for name, count := range stats.Resources {
		resList = append(resList, ResourceCount{name, count})
	}

	sort.Slice(resList, func(i, j int) bool {
		if resList[i].Count == resList[j].Count {
			return resList[i].Name < resList[j].Name
		}
		return resList[i].Count > resList[j].Count
	})

	if resList[0].Name != "/b" || resList[0].Count != 10 {
		t.Errorf("Первым должен быть /b, получен %+v", resList[0])
	}
	if resList[1].Name != "/a" || resList[2].Name != "/c" {
		t.Errorf("При равенстве должна быть алфавитная сортировка. Получено: %+v, %+v", resList[1], resList[2])
	}
}

func TestProcessReader_DateFiltering(t *testing.T) {
	logData := `192.0.2.1 - - [01/Mar/2026:10:00:00 +0000] "GET /a HTTP/1.1" 200 100 "-" "curl"
192.0.2.2 - - [02/Mar/2026:12:00:00 +0000] "GET /b HTTP/1.1" 200 200 "-" "curl"
192.0.2.3 - - [03/Mar/2026:15:00:00 +0000] "GET /c HTTP/1.1" 200 300 "-" "curl"`

	fromTime, _ := time.Parse("2006-01-02", "2026-03-01")
	toTime, _ := time.Parse("2006-01-02", "2026-03-02")
	toTime = toTime.Add(24 * time.Hour)

	stats := &Stats{
		StatusCodes: make(map[int]int),
		Resources:   make(map[string]int),
		Protocols:   make(map[string]int),
		Weekdays:    make(map[time.Weekday]int),
	}

	err := processReader(strings.NewReader(logData), stats, fromTime, toTime)
	if err != nil {
		t.Fatalf("Ошибка: %v", err)
	}

	if stats.TotalRequests != 2 {
		t.Errorf("Ожидалось 2 запроса после фильтрации, получено %d", stats.TotalRequests)
	}
	if stats.ProcessedLines != 3 {
		t.Errorf("Ожидалось 3 прочитанных строки, получено %d", stats.ProcessedLines)
	}
}

func TestGenerators(t *testing.T) {
	data := ReportData{
		TotalRequestsCount:  1,
		ResponseSizeInBytes: ResponseSize{Average: 100, Max: 100, P95: 100},
		Resources:           []ResourceStat{{Name: "/test", Count: 1}},
		ResponseCodes:       []CodeStat{{Code: 200, Count: 1}},
		Protocols:           []ProtocolStat{{Protocol: "HTTP/1.1", Count: 1}},
		Weekdays:            []WeekdayStat{{Day: "Monday", Count: 1}},
	}

	md := generateMarkdown(data)
	if !strings.Contains(md, "# Incident Radar Report") || !strings.Contains(md, "| /test | 1 |") {
		t.Error("generateMarkdown вернул неверный результат")
	}

	adoc := generateASCIIDoc(data)
	if !strings.Contains(adoc, "= Incident Radar Report") || !strings.Contains(adoc, "|===") {
		t.Error("generateASCIIDoc вернул неверный результат")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "test.md")
	if err := saveReport(path, []byte("test")); err != nil {
		t.Fatalf("Ошибка сохранения: %v", err)
	}
	if err := saveReport(path, []byte("test2")); err == nil {
		t.Error("Ожидалась ошибка при перезаписи файла")
	}
}
