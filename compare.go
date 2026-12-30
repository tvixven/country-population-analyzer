package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

type CompareReport struct {
	Country       string  `json:"country"`
	Unit          string  `json:"unit"`
	FirstAverage  float64 `json:"first_average"`
	SecondAverage float64 `json:"second_average"`
	Difference    float64 `json:"difference_thousands"`
}

func compareSavedDatasets(firstPath, secondPath, outPath string, overwrite bool) error {
	if strings.TrimSpace(firstPath) == "" || strings.TrimSpace(secondPath) == "" || strings.TrimSpace(outPath) == "" {
		return errors.New("шляхи до першого набору, другого набору та звіту є обов'язковими")
	}

	firstDS, firstSeries, err := loadDatasetFromFile(firstPath)
	if err != nil {
		return fmt.Errorf("перший набір: %w", err)
	}
	secondDS, secondSeries, err := loadDatasetFromFile(secondPath)
	if err != nil {
		return fmt.Errorf("другий набір: %w", err)
	}

	firstCountry := strings.TrimSpace(firstDS.Subject)
	secondCountry := strings.TrimSpace(secondDS.Subject)
	if firstCountry == "" || secondCountry == "" {
		return errors.New("назва країни в одному з наборів порожня")
	}
	if !strings.EqualFold(firstCountry, secondCountry) {
		return fmt.Errorf("набори належать різним країнам: %q та %q", firstCountry, secondCountry)
	}

	firstReport, err := firstSeries.Analyze()
	if err != nil {
		return fmt.Errorf("аналіз першого набору: %w", err)
	}
	secondReport, err := secondSeries.Analyze()
	if err != nil {
		return fmt.Errorf("аналіз другого набору: %w", err)
	}

	report := CompareReport{
		Country:       firstCountry,
		Unit:          defaultUnit,
		FirstAverage:  firstReport.Average,
		SecondAverage: secondReport.Average,
		Difference:    secondReport.Average - firstReport.Average,
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(report); err != nil {
		return fmt.Errorf("серіалізація звіту порівняння: %w", err)
	}

	if overwrite {
		if err := os.WriteFile(outPath, buf.Bytes(), 0o600); err != nil {
			return fmt.Errorf("запис звіту порівняння %q: %w", outPath, err)
		}
		return nil
	}

	if err := writeNewFile(outPath, buf.Bytes()); err != nil {
		return fmt.Errorf("збереження звіту порівняння: %w", err)
	}
	return nil
}
