package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tvixven/country-population-analyzer/analyzer"
)

const (
	schemaVersionV1   = "population-dataset/v1"
	variantID         = "country-population-analyzer"
	defaultUnit       = "тис. осіб"
	sourceGenerator   = "generator"
	maxInputFileBytes = 1 << 20 // 1 MiB
)

type DatasetJSON struct {
	SchemaVersion string `json:"schema_version"`
	Variant       string `json:"variant"`
	Subject       string `json:"subject"`
	Unit          string `json:"unit"`
	Source        string `json:"source"`
	CollectedAt   string `json:"collected_at"`
	Seed          *int64 `json:"seed,omitempty"`
	Count         *int   `json:"count,omitempty"`
	Values        []int  `json:"values"`
}

func buildDatasetJSON(series analyzer.PopulationSeries, collectedAt time.Time, seed *int64) DatasetJSON {
	vals := series.Values()
	raw := make([]int, len(vals))
	for i, v := range vals {
		raw[i] = int(v)
	}
	cnt := len(raw)

	return DatasetJSON{
		SchemaVersion: schemaVersionV1,
		Variant:       variantID,
		Subject:       series.Country(),
		Unit:          defaultUnit,
		Source:        sourceGenerator,
		CollectedAt:   collectedAt.Format(time.RFC3339),
		Seed:          seed,
		Count:         &cnt,
		Values:        raw,
	}
}

func marshalDatasetJSON(ds DatasetJSON) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(ds); err != nil {
		return nil, fmt.Errorf("серіалізація JSON: %w", err)
	}
	return buf.Bytes(), nil
}

func loadDatasetFromFile(path string) (DatasetJSON, analyzer.PopulationSeries, error) {
	info, err := os.Stat(path)
	if err != nil {
		return DatasetJSON{}, analyzer.PopulationSeries{}, fmt.Errorf("не вдалося відкрити вхідний файл %q: %w", path, err)
	}
	if info.IsDir() {
		return DatasetJSON{}, analyzer.PopulationSeries{}, fmt.Errorf("шлях %q є каталогом, очікувався файл", path)
	}

	f, err := os.Open(path)
	if err != nil {
		return DatasetJSON{}, analyzer.PopulationSeries{}, fmt.Errorf("відкриття файла %q: %w", path, err)
	}
	ds, series, readErr := parseAndValidateDataset(f)
	if closeErr := f.Close(); closeErr != nil && readErr == nil {
		return DatasetJSON{}, analyzer.PopulationSeries{}, fmt.Errorf("закриття файла %q: %w", path, closeErr)
	}
	return ds, series, readErr
}

func parseAndValidateDataset(r io.Reader) (DatasetJSON, analyzer.PopulationSeries, error) {
	raw, err := io.ReadAll(io.LimitReader(r, maxInputFileBytes+1))
	if err != nil {
		return DatasetJSON{}, analyzer.PopulationSeries{}, fmt.Errorf("читання даних: %w", err)
	}
	if len(raw) > maxInputFileBytes {
		return DatasetJSON{}, analyzer.PopulationSeries{}, errors.New("розмір JSON-файла перевищує обмеження у 1 МіБ (1 048 576 байтів)")
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return DatasetJSON{}, analyzer.PopulationSeries{}, errors.New("вхідний JSON-файл порожній")
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()

	var ds DatasetJSON
	if err := dec.Decode(&ds); err != nil {
		return DatasetJSON{}, analyzer.PopulationSeries{}, fmt.Errorf("некоректний формат або невідомі поля JSON: %w", err)
	}

	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return DatasetJSON{}, analyzer.PopulationSeries{}, errors.New("після основного JSON-документа виявлено сторонній текст або другий документ")
	}

	if ds.SchemaVersion != schemaVersionV1 {
		return DatasetJSON{}, analyzer.PopulationSeries{}, fmt.Errorf("непідтримувана версія схеми %q (очікується %q)", ds.SchemaVersion, schemaVersionV1)
	}
	if ds.Variant != variantID {
		return DatasetJSON{}, analyzer.PopulationSeries{}, fmt.Errorf("невідповідний ідентифікатор варіанта %q (очікується %q)", ds.Variant, variantID)
	}
	if strings.TrimSpace(ds.Unit) != defaultUnit {
		return DatasetJSON{}, analyzer.PopulationSeries{}, fmt.Errorf("некоректні одиниці вимірювання %q (очікується %q)", ds.Unit, defaultUnit)
	}
	if ds.Source != sourceGenerator {
		return DatasetJSON{}, analyzer.PopulationSeries{}, fmt.Errorf("некоректне походження набору %q (очікується %q)", ds.Source, sourceGenerator)
	}
	if _, err := time.Parse(time.RFC3339, ds.CollectedAt); err != nil {
		return DatasetJSON{}, analyzer.PopulationSeries{}, fmt.Errorf("час отримання набору має відповідати RFC 3339: %w", err)
	}
	if utf8.RuneCountInString(strings.TrimSpace(ds.Subject)) > maxSubjectLen {
		return DatasetJSON{}, analyzer.PopulationSeries{}, fmt.Errorf("довжина предметного параметра перевищує %d символів", maxSubjectLen)
	}
	if ds.Values == nil {
		return DatasetJSON{}, analyzer.PopulationSeries{}, errors.New("відсутній обов'язковий масив values")
	}
	if ds.Count != nil && *ds.Count != len(ds.Values) {
		return DatasetJSON{}, analyzer.PopulationSeries{}, fmt.Errorf("поле count (%d) не збігається з фактичною кількістю елементів (%d)", *ds.Count, len(ds.Values))
	}

	series, err := analyzer.NewPopulationSeries(ds.Subject, ds.Values)
	if err != nil {
		return DatasetJSON{}, analyzer.PopulationSeries{}, fmt.Errorf("порушення предметних правил набору: %w", err)
	}

	return ds, series, nil
}

func writeNewFile(path string, content []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("не вдалося створити файл %q (перезапис заборонено або відсутній каталог): %w", path, err)
	}

	n, writeErr := f.Write(content)
	if writeErr == nil && n != len(content) {
		writeErr = io.ErrShortWrite
	}
	closeErr := f.Close()

	if err := errors.Join(writeErr, closeErr); err != nil {
		if rmErr := os.Remove(path); rmErr != nil {
			return fmt.Errorf("помилка запису %q (%v) та невдале прибирання неповного файла (%v)", path, err, rmErr)
		}
		return fmt.Errorf("помилка запису файла %q (неповний файл видалено): %w", path, err)
	}
	return nil
}
