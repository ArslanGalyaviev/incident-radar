package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"
)

func generateMarkdown(data ReportData) string {
	var sb strings.Builder
	sb.WriteString("# Incident Radar Report\n\n")
	sb.WriteString("## Files\n\n")
	for _, file := range data.Files {
		fmt.Fprintf(&sb, "- %s\n", file)
	}
	sb.WriteString("\n")
	sb.WriteString("## Summary\n\n")
	sb.WriteString("| Metric | Value |\n")
	sb.WriteString("| :--- | :--- |\n")
	fmt.Fprintf(&sb, "| Total Requests | %d |\n", data.TotalRequestsCount)
	fmt.Fprintf(&sb, "| Average Response Size | %.2f |\n", data.ResponseSizeInBytes.Average)
	fmt.Fprintf(&sb, "| Max Response Size | %d |\n", data.ResponseSizeInBytes.Max)
	fmt.Fprintf(&sb, "| P95 Response Size | %d |\n\n", data.ResponseSizeInBytes.P95)

	sb.WriteString("## Top Resources\n\n")
	sb.WriteString("| Resource | Count |\n")
	sb.WriteString("| :--- | :--- |\n")
	for _, res := range data.Resources {
		fmt.Fprintf(&sb, "| %s | %d |\n", res.Name, res.Count)
	}
	sb.WriteString("\n")

	sb.WriteString("## Response Codes\n\n")
	sb.WriteString("| Code | Count |\n")
	sb.WriteString("| :--- | :--- |\n")
	for _, code := range data.ResponseCodes {
		codeStr := fmt.Sprintf("%d", code.Code)
		if txt := http.StatusText(code.Code); txt != "" {
			codeStr += " " + txt
		}
		fmt.Fprintf(&sb, "| %s | %d |\n", codeStr, code.Count)
	}
	sb.WriteString("\n")

	sb.WriteString("## Protocols\n\n")
	sb.WriteString("| Protocol | Count |\n")
	sb.WriteString("| :--- | :--- |\n")
	for _, p := range data.Protocols {
		fmt.Fprintf(&sb, "| %s | %d |\n", p.Protocol, p.Count)
	}
	sb.WriteString("\n")

	sb.WriteString("## Weekday Distribution\n\n")
	sb.WriteString("| Day | Count |\n")
	sb.WriteString("| :--- | :--- |\n")
	for _, wd := range data.Weekdays {
		fmt.Fprintf(&sb, "| %s | %d |\n", wd.Day, wd.Count)
	}
	sb.WriteString("\n")
	return sb.String()
}

func saveReport(path string, content []byte) error {
	//nolint:gosec // Путь к файлу берется из аргументов
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if os.IsExist(err) {
			return fmt.Errorf("файл отчета уже существует")
		}
		return err
	}
	defer func() { _ = file.Close() }()

	_, err = file.Write(content)
	return err
}

func generateASCIIDoc(data ReportData) string {
	var sb strings.Builder
	sb.WriteString("= Incident Radar Report\n\n")
	sb.WriteString("== Files\n\n")
	for _, file := range data.Files {
		fmt.Fprintf(&sb, "* %s\n", file)
	}
	sb.WriteString("\n")
	sb.WriteString("== Summary\n\n")
	sb.WriteString("[cols=\"2,1\"]\n|===\n| Metric | Value\n")
	fmt.Fprintf(&sb, "| Total Requests | %d\n", data.TotalRequestsCount)
	fmt.Fprintf(&sb, "| Average Response Size | %.2f\n", data.ResponseSizeInBytes.Average)
	fmt.Fprintf(&sb, "| Max Response Size | %d\n", data.ResponseSizeInBytes.Max)
	fmt.Fprintf(&sb, "| P95 Response Size | %d\n", data.ResponseSizeInBytes.P95)
	sb.WriteString("|===\n\n")

	sb.WriteString("== Top Resources\n\n")
	sb.WriteString("[cols=\"2,1\"]\n|===\n| Resource | Count\n")
	for _, res := range data.Resources {
		fmt.Fprintf(&sb, "| %s | %d\n", res.Name, res.Count)
	}
	sb.WriteString("|===\n\n")

	sb.WriteString("== Response Codes\n\n")
	sb.WriteString("[cols=\"2,1\"]\n|===\n| Code | Count\n")
	for _, code := range data.ResponseCodes {
		statusText := http.StatusText(code.Code)
		codeStr := fmt.Sprintf("%d", code.Code)
		if statusText != "" {
			codeStr = fmt.Sprintf("%d %s", code.Code, statusText)
		}
		fmt.Fprintf(&sb, "| %s | %d\n", codeStr, code.Count)
	}
	sb.WriteString("|===\n\n")

	sb.WriteString("== Protocols\n\n")
	sb.WriteString("[cols=\"2,1\"]\n|===\n| Protocol | Count\n")
	for _, p := range data.Protocols {
		fmt.Fprintf(&sb, "| %s | %d\n", p.Protocol, p.Count)
	}
	sb.WriteString("|===\n\n")

	sb.WriteString("== Weekday Distribution\n\n")
	sb.WriteString("[cols=\"2,1\"]\n|===\n| Day | Count\n")
	for _, wd := range data.Weekdays {
		fmt.Fprintf(&sb, "| %s | %d\n", wd.Day, wd.Count)
	}
	sb.WriteString("|===\n")

	return sb.String()
}
