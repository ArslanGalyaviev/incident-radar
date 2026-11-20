// Package main implements the Incident Radar CLI application.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("incident-radar", flag.ContinueOnError)

	var path string
	fs.StringVar(&path, "path", "", "Путь к файлу, glob-маске или URL")
	fs.StringVar(&path, "p", "", "Алиас для --path")

	var outputFormat string
	fs.StringVar(&outputFormat, "format", "json", "Тип вывода логов(json или markdown)")
	fs.StringVar(&outputFormat, "f", "json", "Алиас для --format")

	var outputPath string
	fs.StringVar(&outputPath, "output", "", "Путь к отчёту")
	fs.StringVar(&outputPath, "o", "", "Алиас для --output")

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
	}
	if !fromTime.IsZero() && !toTime.IsZero() {
		if !fromTime.Before(toTime) {
			fmt.Fprintln(os.Stderr, "Ошибка: from должно быть меньше to")
			return 2
		}
	}
	if *to != "" {
		toTime = toTime.Add(24 * time.Hour)
	}

	if outputFormat != "json" && outputFormat != "markdown" && outputFormat != "asciidoc" {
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
		if outputFormat == "asciidoc" && !strings.HasSuffix(outputPath, ".adoc") {
			fmt.Fprintln(os.Stderr, "Ошибка: формат файла для отчета не соответствует типу отчета")
			return 2
		}
	}

	stats := &Stats{
		StatusCodes: make(map[int]int),
		Resources:   make(map[string]int),
		Protocols:   make(map[string]int),
		Weekdays:    make(map[time.Weekday]int),
	}
	var sourceList []string

	if strings.HasPrefix(path, "http") {
		var req *http.Request
		req, err = http.NewRequestWithContext(context.Background(), http.MethodGet, path, nil)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Ошибка: не удалось создать HTTP-запрос")
			return 2
		}

		client := &http.Client{Timeout: 10 * time.Second}
		var resp *http.Response
		resp, err = client.Do(req)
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
		var matches []string
		matches, err = filepath.Glob(path)
		if err != nil || len(matches) == 0 {
			fmt.Fprintln(os.Stderr, "Ошибка: файлы по маске не найдены")
			return 2
		}

		for _, filePath := range matches {
			if !strings.HasSuffix(filePath, ".log") && !strings.HasSuffix(filePath, ".txt") {
				continue
			}
			var file *os.File
			//nolint:gosec // Путь к файлу берется из аргументов, это ожидаемое поведение
			file, err = os.Open(filePath)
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

	reportData := buildReportData(stats, sourceList)

	var content []byte
	var errGen error

	switch outputFormat {
	case "json":
		content, errGen = json.MarshalIndent(reportData, "", "  ")
		if errGen != nil {
			fmt.Fprintf(os.Stderr, "Ошибка генерации JSON: %v\n", errGen)
			return 1
		}
	case "markdown":
		content = []byte(generateMarkdown(reportData))
	case "asciidoc":
		content = []byte(generateASCIIDoc(reportData))
	}

	if outputPath != "" {
		err = saveReport(outputPath, content)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка сохранения отчета: %v\n", err)
			return 2
		}
		fmt.Printf("Отчет успешно сохранен в %s\n", outputPath)
	} else {
		fmt.Print(string(content))
	}

	return 0
}
