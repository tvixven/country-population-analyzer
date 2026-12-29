package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"strconv"
	"time"

	"github.com/tvixven/country-population-analyzer/analyzer"
)

//go:embed report.tmpl.html
var embeddedReportTemplate string

type ValueRow struct {
	Position int
	Value    int
}

type HTMLReportView struct {
	AppName      string
	ReportTitle  string
	VariantTitle string
	Country      string
	DataSource   string
	RunMode      string
	CollectedAt  string
	GeneratedAt  string
	Unit         string
	SeedInfo     string
	Count        int
	Sum          int
	Min          int
	Max          int
	Average      float64
	Categories   []analyzer.CategoryStat
	Duplicates   []analyzer.DuplicateStat
	Items        []ValueRow
}

func buildHTMLReportView(
	series analyzer.PopulationSeries,
	report analyzer.AnalysisReport,
	dataSource string,
	runMode string,
	collectedAt string,
	generatedAt time.Time,
	seed *int64,
) HTMLReportView {
	vals := series.Values()
	items := make([]ValueRow, len(vals))
	for i, v := range vals {
		items[i] = ValueRow{
			Position: i + 1,
			Value:    int(v),
		}
	}

	seedText := "не використовувався"
	if seed != nil {
		seedText = strconv.FormatInt(*seed, 10)
	}

	return HTMLReportView{
		AppName:      appName,
		ReportTitle:  "Аналітичний звіт про чисельність населення",
		VariantTitle: variantInfo,
		Country:      report.Country,
		DataSource:   dataSource,
		RunMode:      runMode,
		CollectedAt:  collectedAt,
		GeneratedAt:  generatedAt.UTC().Format(time.RFC3339),
		Unit:         defaultUnit,
		SeedInfo:     seedText,
		Count:        report.Count,
		Sum:          report.Sum,
		Min:          int(report.Min),
		Max:          int(report.Max),
		Average:      report.Average,
		Categories:   report.Categories,
		Duplicates:   report.Duplicates,
		Items:        items,
	}
}

func renderHTMLReport(tmplSource string, view HTMLReportView) ([]byte, error) {
	tmpl, err := template.New("report").Option("missingkey=error").Parse(tmplSource)
	if err != nil {
		return nil, fmt.Errorf("помилка розбору HTML-шаблону: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, view); err != nil {
		return nil, fmt.Errorf("помилка виконання HTML-шаблону: %w", err)
	}
	return buf.Bytes(), nil
}
