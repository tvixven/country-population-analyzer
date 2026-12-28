package main

import (
	"fmt"

	"github.com/charmbracelet/huh"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/population"
)

func main() {
	var count int
	var country string

	fmt.Print("Введіть кількість значень (від 5 до 100): ")
	_, err := fmt.Scan(&count)
	if err != nil || count < 5 || count > 100 {
		fmt.Println("Помилка: кількість має бути від 5 до 100")
		return
	}

	// Інтерактивне меню huh для вибору країни
	errHuh := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Оберіть країну (Стрілки Вгору/Вниз, Enter для вибору):").
				Options(
					huh.NewOption("Україна (Ukraine)", "Ukraine"),
					huh.NewOption("Польща (Poland)", "Poland"),
					huh.NewOption("Німеччина (Germany)", "Germany"),
					huh.NewOption("Зламати програму порожньою назвою (для тесту)", ""),
				).
				Value(&country),
		),
	).Run()
	if errHuh != nil {
		fmt.Println("Помилка меню:", errHuh)
		return
	}

	values, err := population.Generate(count, country)
	if err != nil {
		fmt.Println("Помилка генератора:", err)
		return
	}

	fmt.Printf("Отримані дані (тис. осіб): %v\n", values)

	minVal, maxVal, sum := values[0], values[0], 0
	categories := map[string]int{
		"Мала країна":        0,
		"Середня країна":     0,
		"Велика країна":      0,
		"Дуже велика країна": 0,
	}

	for _, v := range values {
		sum += v
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
		switch {
		case v <= 5000:
			categories["Мала країна"]++
		case v <= 25000:
			categories["Середня країна"]++
		case v <= 60000:
			categories["Велика країна"]++
		default:
			categories["Дуже велика країна"]++
		}
	}

	avg := float64(sum) / float64(len(values))

	fmt.Printf("Мінімум: %d\n", minVal)
	fmt.Printf("Максимум: %d\n", maxVal)
	fmt.Printf("Сума: %d\n", sum)
	fmt.Printf("Середнє: %.2f\n\n", avg)

	fmt.Println("Категорії:")
	for _, k := range []string{"Мала країна", "Середня країна", "Велика країна", "Дуже велика країна"} {
		fmt.Printf("  %s: %d\n", k, categories[k])
	}

	// Пошук повторів двома способами
	dupNested := 0
	for i := 0; i < len(values); i++ {
		for j := i + 1; j < len(values); j++ {
			if values[i] == values[j] {
				dupNested++
				break
			}
		}
	}

	freqMap := make(map[int]int)
	for _, v := range values {
		freqMap[v]++
	}
	dupMap := 0
	for _, c := range freqMap {
		if c > 1 {
			dupMap++
		}
	}

	fmt.Printf("\nКількість повторів (вкладені цикли): %d\n", dupNested)
	fmt.Printf("Кількість повторів (через map): %d\n", dupMap)

	fmt.Println("\n--- ОБОВ'ЯЗКОВІ ПЕРЕВІРКИ ---")
	_, emptyErr := population.Generate(5, "")
	if emptyErr != nil {
		fmt.Println("1. Порожня країна повертає error: Успіх")
	}

	s1, _ := population.GenerateWithSeed(5, country, 42)
	s2, _ := population.GenerateWithSeed(5, country, 42)
	if fmt.Sprintf("%v", s1) == fmt.Sprintf("%v", s2) {
		fmt.Println("2. Однакові seed дають однакові зрізи: УСПІХ")
	}

	s3, _ := population.GenerateWithSeed(5, country, 99)
	if fmt.Sprintf("%v", s1) != fmt.Sprintf("%v", s3) {
		fmt.Println("3. Зміна seed змінює зріз: УСПІХ")
	}
}
