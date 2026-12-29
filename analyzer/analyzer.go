package analyzer

import (
	"errors"
	"fmt"
	"strings"
)

const (
	MinSampleSize = 5
	MaxSampleSize = 100
	MinPopulation = 1
)

// PopulationCount — предметний тип для кількості населення (у тис. осіб).
type PopulationCount int

// PopulationSeries — набір вхідних даних про населення для конкретної країни.
type PopulationSeries struct {
	country string
	values  []PopulationCount
}

// CategoryStat — кількість значень у конкретній предметній категорії.
type CategoryStat struct {
	Name  string
	Count int
}

// DuplicateStat — повторюване значення та частота його появи.
type DuplicateStat struct {
	Value PopulationCount
	Count int
}

// AnalysisReport — повний структурований результат аналізу.
type AnalysisReport struct {
	Country    string
	Count      int
	Sum        int
	Min        PopulationCount
	Max        PopulationCount
	Average    float64
	Categories []CategoryStat
	Duplicates []DuplicateStat
}

// NewPopulationSeries створює валідний набір даних, перевіряючи всі інваріанти.
func NewPopulationSeries(country string, rawValues []int) (PopulationSeries, error) {
	cleanCountry := strings.TrimSpace(country)
	if cleanCountry == "" {
		return PopulationSeries{}, errors.New("назва країни не може бути порожньою")
	}
	if len(rawValues) < MinSampleSize || len(rawValues) > MaxSampleSize {
		return PopulationSeries{}, fmt.Errorf("кількість значень має бути від %d до %d, отримано %d", MinSampleSize, MaxSampleSize, len(rawValues))
	}

	copied := make([]PopulationCount, len(rawValues))
	for i, v := range rawValues {
		if v < MinPopulation {
			return PopulationSeries{}, fmt.Errorf("значення населення[%d]=%d виходить за межі допустимого діапазону (>= %d)", i, v, MinPopulation)
		}
		copied[i] = PopulationCount(v)
	}

	return PopulationSeries{
		country: cleanCountry,
		values:  copied,
	}, nil
}

// Country повертає назву країни.
func (s PopulationSeries) Country() string {
	return s.country
}

// Values повертає копію зрізу первинних значень населення у вихідному порядку.
func (s PopulationSeries) Values() []PopulationCount {
	res := make([]PopulationCount, len(s.values))
	copy(res, s.values)
	return res
}

// Analyze виконує повний аналіз серії даних та повертає звіт.
func (s PopulationSeries) Analyze() (AnalysisReport, error) {
	if len(s.values) < MinSampleSize {
		return AnalysisReport{}, errors.New("некоректний нульовий або недостатній стан серії даних")
	}

	sum, minVal, maxVal, avg := s.calculateBasicStats()
	categories := s.classifyCategories()
	duplicates := s.findDuplicates()

	return AnalysisReport{
		Country:    s.country,
		Count:      len(s.values),
		Sum:        sum,
		Min:        minVal,
		Max:        maxVal,
		Average:    avg,
		Categories: categories,
		Duplicates: duplicates,
	}, nil
}

func (s PopulationSeries) calculateBasicStats() (int, PopulationCount, PopulationCount, float64) {
	minVal := s.values[0]
	maxVal := s.values[0]
	sum := 0

	for _, v := range s.values {
		sum += int(v)
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}

	avg := float64(sum) / float64(len(s.values))
	return sum, minVal, maxVal, avg
}

func (s PopulationSeries) classifyCategories() []CategoryStat {
	var small, medium, large, veryLarge int

	for _, v := range s.values {
		switch {
		case v <= 5000:
			small++
		case v <= 25000:
			medium++
		case v <= 60000:
			large++
		default:
			veryLarge++
		}
	}

	return []CategoryStat{
		{Name: "Мала країна", Count: small},
		{Name: "Середня країна", Count: medium},
		{Name: "Велика країна", Count: large},
		{Name: "Дуже велика країна", Count: veryLarge},
	}
}

func (s PopulationSeries) findDuplicates() []DuplicateStat {
	freq := make(map[PopulationCount]int)
	var order []PopulationCount

	for _, v := range s.values {
		if freq[v] == 0 {
			order = append(order, v)
		}
		freq[v]++
	}

	var duplicates []DuplicateStat
	for _, v := range order {
		if freq[v] > 1 {
			duplicates = append(duplicates, DuplicateStat{
				Value: v,
				Count: freq[v],
			})
		}
	}

	return duplicates
}
