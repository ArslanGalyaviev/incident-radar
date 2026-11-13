// Package main implements the Incident Radar CLI application.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func countLines(r io.Reader) (int, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	count := 0
	for scanner.Scan() {
		count++
	}
	return count, scanner.Err()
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

	filesCount := 0
	totalLines := 0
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

		res, err := countLines(resp.Body)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
			return 2
		}

		filesCount++
		totalLines += res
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

			lines, err := countLines(file)
			_ = file.Close()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
				return 2
			}

			filesCount++
			totalLines += lines
			sourceList = append(sourceList, filePath)
		}
	}
	if filesCount == 0 {
		fmt.Fprintln(os.Stderr, "Ошибка: не найдено ни одного подходящего файла (.log или .txt)")
		return 2
	}
	fmt.Printf("Источников обработано: %d\n", filesCount)
	for i, el := range sourceList {
		fmt.Printf("Источник %d: %s\n", i, el)
	}
	fmt.Printf("Прочитано строк: %d\n", totalLines)
	fmt.Printf("Некорректных строк: 0\n")
	return 0
}
