package analyzer

import (
	"math"
	"reflect"
	"testing"
)

func TestPopulationSeries_Analyze(t *testing.T) {
	tests := []struct {
		name     string
		country  string
		input    []int
		wantErr  bool
		wantSum  int
		wantMin  PopulationCount
		wantMax  PopulationCount
		wantAvg  float64
		wantCats []CategoryStat
		wantDups []DuplicateStat
	}{
		{
			name:    "коректний статичний набір із повторами",
			country: "Ukraine",
			input:   []int{1000, 5000, 25000, 60000, 5000},
			wantErr: false,
			wantSum: 96000,
			wantMin: 1000,
			wantMax: 60000,
			wantAvg: 19200.0,
			wantCats: []CategoryStat{
				{Name: "Мала країна", Count: 3},
				{Name: "Середня країна", Count: 1},
				{Name: "Велика країна", Count: 1},
				{Name: "Дуже велика країна", Count: 0},
			},
			wantDups: []DuplicateStat{
				{Value: 5000, Count: 2},
			},
		},
		{
			name:    "граничні значення категорій без повторів",
			country: "Poland",
			input:   []int{5000, 5001, 25000, 60000, 60001},
			wantErr: false,
			wantSum: 155002,
			wantMin: 5000,
			wantMax: 60001,
			wantAvg: 31000.4,
			wantCats: []CategoryStat{
				{Name: "Мала країна", Count: 1},
				{Name: "Середня країна", Count: 2},
				{Name: "Велика країна", Count: 1},
				{Name: "Дуже велика країна", Count: 1},
			},
			wantDups: nil,
		},
		{
			name:    "набір із кількома повторами та збереженням порядку",
			country: "Germany",
			input:   []int{10000, 20000, 10000, 30000, 20000, 10000},
			wantErr: false,
			wantSum: 100000,
			wantMin: 10000,
			wantMax: 30000,
			wantAvg: 100000.0 / 6.0,
			wantCats: []CategoryStat{
				{Name: "Мала країна", Count: 0},
				{Name: "Середня країна", Count: 5},
				{Name: "Велика країна", Count: 1},
				{Name: "Дуже велика країна", Count: 0},
			},
			wantDups: []DuplicateStat{
				{Value: 10000, Count: 3},
				{Value: 20000, Count: 2},
			},
		},
		{
			name:    "порожній набір",
			country: "Ukraine",
			input:   []int{},
			wantErr: true,
		},
		{
			name:    "недостатній набір (менше 5 значень)",
			country: "Ukraine",
			input:   []int{1000, 2000, 3000, 4000},
			wantErr: true,
		},
		{
			name:    "значення поза предметним діапазоном (від'ємне або нуль)",
			country: "Ukraine",
			input:   []int{1000, 2000, 0, 4000, 5000},
			wantErr: true,
		},
		{
			name:    "порожня назва країни",
			country: "   ",
			input:   []int{1000, 2000, 3000, 4000, 5000},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			series, err := NewPopulationSeries(tc.country, tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("очікувалася помилка, але отримано nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("неочікувана помилка створення серії: %v", err)
			}

			got, err := series.Analyze()
			if err != nil {
				t.Fatalf("неочікувана помилка аналізу: %v", err)
			}

			if got.Sum != tc.wantSum {
				t.Errorf("Sum: очікувалося %d, отримано %d", tc.wantSum, got.Sum)
			}
			if got.Min != tc.wantMin {
				t.Errorf("Min: очікувалося %d, отримано %d", tc.wantMin, got.Min)
			}
			if got.Max != tc.wantMax {
				t.Errorf("Max: очікувалося %d, отримано %d", tc.wantMax, got.Max)
			}
			if math.Abs(got.Average-tc.wantAvg) > 1e-6 {
				t.Errorf("Average: очікувалося %.6f, отримано %.6f", tc.wantAvg, got.Average)
			}
			if !reflect.DeepEqual(got.Categories, tc.wantCats) {
				t.Errorf("Categories: очікувалося %+v, отримано %+v", tc.wantCats, got.Categories)
			}
			if !reflect.DeepEqual(got.Duplicates, tc.wantDups) {
				t.Errorf("Duplicates: очікувалося %+v, отримано %+v", tc.wantDups, got.Duplicates)
			}
		})
	}
}
