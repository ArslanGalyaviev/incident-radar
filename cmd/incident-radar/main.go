// Package main implements the Incident Radar CLI application.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type LogRecord struct {
	IP       string
	Time     time.Time
	Method   string
	Resource string
	Protocol string
	Status   int
	Size     int
}

type Stats struct {
	FilesCount     int
	ProcessedLines int
	MalformedLines int
	TotalRequests  int
	StatusCodes    map[int]int
	Resources      map[string]int
	Sizes          []int
	MaxSize        int
}

var logRegex = regexp.MustCompile(`^(\S+) \S+ \S+ \[([^\]]+)\] "(\S+) (\S+) (\S+)" (\d{3}) (\d+)`)

func parseLogLine(line string) (LogRecord, error) {
	var record LogRecord
	matches := logRegex.FindStringSubmatch(line)

	if len(matches) != 8 {
		return record, fmt.Errorf("неверный формат")
	}

	t, err := time.Parse("02/Jan/2006:15:04:05 -0700", matches[2])
	if err != nil {
		return record, err
	}

	status, err := strconv.Atoi(matches[6])
	if err != nil {
		return record, err
	}

	size, err := strconv.Atoi(matches[7])
	if err != nil {
		return record, err
	}

	record.IP = matches[1]
	record.Time = t
	record.Method = matches[3]
	record.Resource = matches[4]
	record.Protocol = matches[5]
	record.Status = status
	record.Size = size

	return record, nil
}

func processReader(r io.Reader, stats *Stats, fromTime, toTime time.Time) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		stats.ProcessedLines++

		record, err := parseLogLine(line)
		if err != nil {
			stats.MalformedLines++
			fmt.Fprintln(os.Stderr, "WARN: skipped malformed log line")
			continue
		}

		if !fromTime.IsZero() && record.Time.Before(fromTime) {
			continue
		}
		if !toTime.IsZero() && record.Time.After(toTime) {
			continue
		}

		stats.TotalRequests++
		stats.StatusCodes[record.Status]++
		stats.Resources[record.Resource]++
		stats.Sizes = append(stats.Sizes, record.Size)

		if record.Size > stats.MaxSize {
			stats.MaxSize = record.Size
		}
	}
	return scanner.Err()
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("incident-radar", flag.ContinueOnError)

	var path string
	fs.StringVar(&path, "path", "", "Путь к файлу, glob-маске или URL")
	fs.StringVar(&path, "p", "", "Алиас для --path")

	var outputFormat string
	fs.StringVar(&outputFormat, "output-format", "json", "Тип вывода логов(json или markdown)")
	fs.StringVar(&outputFormat, "f", "json", "Алиас для --output-format")

	var outputPath string
	fs.StringVar(&outputPath, "output-path", "", "Путь к отчёту")
	fs.StringVar(&outputPath, "o", "", "Алиас для --output-path")

	from := fs.String("from", "", "Левая граница периода")
	to := fs.String("to", "", "Правая граница периода")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	if path == "" {
		fmt.Fprintln(os.Stderr, "Ошибка: необходимо указать путь к файлу")
		return 2
	}

	var fromTime, toTime time.Time
	var err error
	if *from != "" {
		fromTime, err = time.Parse(time.DateOnly, *from)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Ошибка: параметр from задан в неверном формате")
			return 2
		}
	}
	if *to != "" {
		toTime, err = time.Parse(time.DateOnly, *to)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Ошибка: параметр to задан в неверном формате")
			return 2
		}
		toTime = toTime.Add(24 * time.Hour)
	}
	if !fromTime.IsZero() && !toTime.IsZero() {
		if !fromTime.Before(toTime) {
			fmt.Fprintln(os.Stderr, "Ошибка: from должно быть меньше to")
			return 2
		}
	}

	if outputFormat != "json" && outputFormat != "markdown" {
		fmt.Fprintln(os.Stderr, "Ошибка: задан неподдерживаемый формат отчета")
		return 2
	}

	if outputPath != "" {
		if outputFormat == "json" && !strings.HasSuffix(outputPath, ".json") {
			fmt.Fprintln(os.Stderr, "Ошибка: формат файла для отчета не соответствует типу отчета")
			return 2
		}
		if outputFormat == "markdown" && !strings.HasSuffix(outputPath, ".md") {
			fmt.Fprintln(os.Stderr, "Ошибка: формат файла для отчета не соответствует типу отчета")
			return 2
		}
	}

	stats := &Stats{
		StatusCodes: make(map[int]int),
		Resources:   make(map[string]int),
	}
	var sourceList []string
	if strings.HasPrefix(path, "http") {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, path, nil)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Ошибка: не удалось создать HTTP-запрос")
			return 2
		}

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Ошибка: не удалось получить данные из URL")
			return 2
		}
		defer func() { _ = resp.Body.Close() }()

		if resp.StatusCode != http.StatusOK {
			fmt.Fprintln(os.Stderr, "Ошибка: не удалось получить данные из URL")
			return 2
		}

		err = processReader(resp.Body, stats, fromTime, toTime)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
			return 2
		}

		stats.FilesCount++
		sourceList = append(sourceList, path)
	} else {
		matches, err := filepath.Glob(path)
		if err != nil || len(matches) == 0 {
			fmt.Fprintln(os.Stderr, "Ошибка: файлы по маске не найдены")
			return 2
		}

		for _, filePath := range matches {
			if !strings.HasSuffix(filePath, ".log") && !strings.HasSuffix(filePath, ".txt") {
				continue
			}
			//nolint:gosec // Путь к файлу берется из аргументов, это ожидаемое поведение
			file, err := os.Open(filePath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Ошибка открытия %s: %v\n", filePath, err)
				return 2
			}

			err = processReader(file, stats, fromTime, toTime)
			_ = file.Close()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
				return 2
			}

			stats.FilesCount++
			sourceList = append(sourceList, filePath)
		}
	}
	if stats.FilesCount == 0 {
		fmt.Fprintln(os.Stderr, "Ошибка: не найдено ни одного подходящего файла (.log или .txt)")
		return 2
	}
	fmt.Printf("Источников обработано: %d\n", stats.FilesCount)
	for i, el := range sourceList {
		fmt.Printf("Источник %d: %s\n", i, el)
	}
	fmt.Printf("Прочитано строк: %d\n", stats.ProcessedLines)
	fmt.Printf("Некорректных строк: %d\n", stats.MalformedLines)
	fmt.Printf("Всего запросов: %d\n", stats.TotalRequests)

	if stats.TotalRequests > 0 {
		sum := 0
		for _, s := range stats.Sizes {
			sum += s
		}
		avg := float64(sum) / float64(len(stats.Sizes))

		sort.Ints(stats.Sizes)

		p95Index := int(math.Ceil(0.95*float64(len(stats.Sizes)))) - 1
		p95Index = max(p95Index, 0)
		p95 := stats.Sizes[p95Index]

		fmt.Printf("Средний размер: %.2f\n", avg)
		fmt.Printf("Макс. размер: %d\n", stats.MaxSize)
		fmt.Printf("p95: %d\n", p95)
	} else {
		fmt.Printf("Средний размер: 0.00\n")
		fmt.Printf("Макс. размер: %d\n", stats.MaxSize)
		fmt.Printf("p95: 0\n")
	}

	fmt.Printf("Коды ответа:\n")
	var codes []int
	for c := range stats.StatusCodes {
		codes = append(codes, c)
	}
	sort.Ints(codes)
	for _, c := range codes {
		fmt.Printf("  %d: %d\n", c, stats.StatusCodes[c])
	}

	type ResourceCount struct {
		Name  string
		Count int
	}

	var resList []ResourceCount
	for name, count := range stats.Resources {
		resList = append(resList, ResourceCount{Name: name, Count: count})
	}

	sort.Slice(resList, func(i, j int) bool {
		if resList[i].Count == resList[j].Count {
			return resList[i].Name < resList[j].Name
		}
		return resList[i].Count > resList[j].Count
	})

	fmt.Printf("Top-10 ресурсов:\n")
	limit := min(len(resList), 10)
	for i := range limit {
		fmt.Printf("   %s: %d\n", resList[i].Name, resList[i].Count)
	}
	return 0
}
