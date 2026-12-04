package main

import (
	"math"
	"sort"
	"time"
)

type Stats struct {
	FilesCount     int
	ProcessedLines int
	MalformedLines int
	TotalRequests  int
	StatusCodes    map[int]int
	Resources      map[string]int
	Protocols      map[string]int
	Weekdays       map[time.Weekday]int
	Sizes          []int
	MaxSize        int
}

type ReportData struct {
	Files               []string       `json:"files"`
	TotalRequestsCount  int            `json:"totalRequestsCount"`
	ResponseSizeInBytes ResponseSize   `json:"responseSizeInBytes"`
	Resources           []ResourceStat `json:"resources"`
	ResponseCodes       []CodeStat     `json:"responseCodes"`
	Protocols           []ProtocolStat `json:"protocols"`
	Weekdays            []WeekdayStat  `json:"weekdays"`
}

type WeekdayStat struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
}

type ResponseSize struct {
	Average float64 `json:"average"`
	Max     int     `json:"max"`
	P95     int     `json:"p95"`
}

type ResourceStat struct {
	Name  string `json:"resource"`
	Count int    `json:"count"`
}

type CodeStat struct {
	Code  int `json:"code"`
	Count int `json:"count"`
}

type ProtocolStat struct {
	Protocol string `json:"protocol"`
	Count    int    `json:"count"`
}

func buildReportData(stats *Stats, sourceList []string) ReportData {
	data := ReportData{
		Files:              sourceList,
		TotalRequestsCount: stats.TotalRequests,
		Resources:          make([]ResourceStat, 0),
		ResponseCodes:      make([]CodeStat, 0),
		Protocols:          make([]ProtocolStat, 0),
		Weekdays:           make([]WeekdayStat, 0),
	}

	if stats.TotalRequests > 0 {
		sum := int64(0)
		for _, s := range stats.Sizes {
			sum += int64(s)
		}
		avg := float64(sum) / float64(len(stats.Sizes))
		data.ResponseSizeInBytes.Average = math.Round(avg*100) / 100
		sort.Ints(stats.Sizes)

		p95Index := int(math.Ceil(0.95*float64(len(stats.Sizes)))) - 1
		p95Index = max(p95Index, 0)
		data.ResponseSizeInBytes.P95 = stats.Sizes[p95Index]
		data.ResponseSizeInBytes.Max = stats.MaxSize
	}

	for name, count := range stats.Resources {
		data.Resources = append(data.Resources, ResourceStat{Name: name, Count: count})
	}
	sort.Slice(data.Resources, func(i, j int) bool {
		if data.Resources[i].Count == data.Resources[j].Count {
			return data.Resources[i].Name < data.Resources[j].Name
		}
		return data.Resources[i].Count > data.Resources[j].Count
	})
	if len(data.Resources) > 10 {
		data.Resources = data.Resources[:10]
	}

	for code, count := range stats.StatusCodes {
		data.ResponseCodes = append(data.ResponseCodes, CodeStat{Code: code, Count: count})
	}
	sort.Slice(data.ResponseCodes, func(i, j int) bool { return data.ResponseCodes[i].Code < data.ResponseCodes[j].Code })

	for proto, count := range stats.Protocols {
		data.Protocols = append(data.Protocols, ProtocolStat{Protocol: proto, Count: count})
	}
	sort.Slice(data.Protocols, func(i, j int) bool { return data.Protocols[i].Protocol < data.Protocols[j].Protocol })

	daysOrder := []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday, time.Saturday, time.Sunday}
	for _, d := range daysOrder {
		if count, ok := stats.Weekdays[d]; ok {
			data.Weekdays = append(data.Weekdays, WeekdayStat{Day: d.String(), Count: count})
		}
	}

	return data
}
