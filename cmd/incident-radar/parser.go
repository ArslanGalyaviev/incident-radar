package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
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

var logRegex = regexp.MustCompile(`^(\S+) \S+ \S+ \[([^\]]+)\] "(\S+) (\S+) (\S+)" (\d{3}) (\d+) "[^"]*" "[^"]*"$`)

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
	reader := bufio.NewReader(r)

	for {
		line, err := reader.ReadString('\n')

		if err != nil && err != io.EOF {
			return err
		}

		line = strings.TrimRight(line, "\r\n")

		if strings.TrimSpace(line) != "" {
			stats.ProcessedLines++
			record, parseErr := parseLogLine(line)

			if parseErr != nil {
				stats.MalformedLines++
				fmt.Fprintln(os.Stderr, "WARN: skipped malformed log line")
			} else {
				validFrom := fromTime.IsZero() || !record.Time.Before(fromTime)
				validTo := toTime.IsZero() || record.Time.Before(toTime)

				if validFrom && validTo {
					stats.TotalRequests++
					stats.StatusCodes[record.Status]++
					stats.Resources[record.Resource]++
					stats.Protocols[record.Protocol]++
					stats.Weekdays[record.Time.Weekday()]++
					stats.Sizes = append(stats.Sizes, record.Size)

					if record.Size > stats.MaxSize {
						stats.MaxSize = record.Size
					}
				}
			}
		}

		if err == io.EOF {
			break
		}
	}

	return nil
}
