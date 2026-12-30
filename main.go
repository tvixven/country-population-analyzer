package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/population"
	"github.com/tvixven/country-population-analyzer/analyzer"
)

const (
	appName            = "country-population-analyzer"
	appVersion         = "2.0.0"
	variantInfo        = "Варіант: Аналіз чисельності населення країн (пакет population)"
	defaultDatasetFile = "dataset.json"
	maxSubjectLen      = 100
	exitSuccess        = 0
	exitDataError      = 1
	exitUsageError     = 2
)

type generatorFunc func(count int, subject string, seed *int64) ([]int, error)

type appDeps struct {
	generate       generatorFunc
	now            func() time.Time
	reportTemplate string
}

func defaultDeps() appDeps {
	return appDeps{
		generate: func(count int, subject string, seed *int64) ([]int, error) {
			if seed != nil {
				return population.GenerateWithSeed(count, subject, *seed)
			}
			return population.Generate(count, subject)
		},
		now:            time.Now,
		reportTemplate: embeddedReportTemplate,
	}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	return runWithDeps(args, stdout, stderr, defaultDeps())
}

func runWithDeps(args []string, stdout, stderr io.Writer, deps appDeps) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "Помилка: не вказано підкоманду. Використовуйте 'help' для довідки.")
		return exitUsageError
	}

	subcommand := args[0]
	switch subcommand {
	case "help", "-h", "--help":
		printHelp(stdout)
		return exitSuccess
	case "version":
		fmt.Fprintf(stdout, "%s версія %s\n", appName, appVersion)
		return exitSuccess
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr, deps)
	case "compare":
		return runCompare(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "Помилка: невідома підкоманда %q. Використовуйте 'help' для довідки.\n", subcommand)
		return exitUsageError
	}
}

func printHelp(w io.Writer) {
	fmt.Fprintf(w, "Програма: %s\n", appName)
	fmt.Fprintf(w, "Наскрізний варіант: %s\n\n", variantInfo)
	fmt.Fprintln(w, "Використання:")
	fmt.Fprintln(w, "  analyze [--mode online] --count <5..100> --subject <країна> [--seed <число>] [--save <файл.json>] [--report <звіт.html>]")
	fmt.Fprintln(w, "  analyze --mode offline [--input <файл.json>] [--report <звіт.html>]")
	fmt.Fprintln(w, "  help")
	fmt.Fprintln(w, "  version")
	fmt.Fprintln(w, "\nРежими роботи (--mode):")
	fmt.Fprintln(w, "  online   Генерація нового набору даних (типовий режим за відсутності --mode)")
	fmt.Fprintln(w, "  offline  Читання збереженого JSON-файла без виклику генератора")
	fmt.Fprintln(w, "\nПрапорці для analyze:")
	fmt.Fprintln(w, "  --mode     Режим роботи: online або offline (типово: online)")
	fmt.Fprintln(w, "  --count    Кількість значень від 5 до 100 включно (обов'язковий в online, заборонений в offline)")
	fmt.Fprintln(w, "  --subject  Назва країни до 100 символів (обов'язковий в online, заборонений в offline)")
	fmt.Fprintln(w, "  --seed     Початкове значення генератора (необов'язковий в online, заборонений в offline)")
	fmt.Fprintln(w, "  --save     Шлях до нового JSON-файла для збереження набору (лише в online)")
	fmt.Fprintln(w, "  --input    Шлях до вхідного JSON-файла (лише в offline, типово: dataset.json у поточному каталозі)")
	fmt.Fprintln(w, "  --report   Шлях до нового HTML-файла звіту (доступний в обох режимах)")
	fmt.Fprintln(w, "\nПравила роботи з файлами:")
	fmt.Fprintln(w, "  Усі типові та відносні шляхи обчислюються від поточного робочого каталогу.")
	fmt.Fprintln(w, "  Перезапис наявних файлів суворо заборонено: для повторного збереження задайте нове ім'я файла.")
}

func runAnalyze(args []string, stdout, stderr io.Writer, deps appDeps) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var mode string
	var count int
	var subject string
	var seed int64
	var savePath string
	var inputPath string
	var reportPath string

	fs.StringVar(&mode, "mode", "online", "режим роботи: online або offline")
	fs.IntVar(&count, "count", 0, "кількість значень (від 5 до 100)")
	fs.StringVar(&subject, "subject", "", "предметний параметр (назва країни)")
	fs.Int64Var(&seed, "seed", 0, "seed для відтворюваної генерації")
	fs.StringVar(&savePath, "save", "", "шлях нового JSON-файла (режим online)")
	fs.StringVar(&inputPath, "input", defaultDatasetFile, "шлях вхідного JSON-файла (режим offline)")
	fs.StringVar(&reportPath, "report", "", "шлях нового HTML-файла звіту")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitSuccess
		}
		return exitUsageError
	}

	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "Помилка: зайві позиційні аргументи: %v\n", fs.Args())
		return exitUsageError
	}

	provided := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		provided[f.Name] = true
	})

	if provided["mode"] && strings.TrimSpace(mode) == "" {
		fmt.Fprintln(stderr, "Помилка: значення --mode не може бути порожнім")
		return exitUsageError
	}
	if mode != "online" && mode != "offline" {
		fmt.Fprintf(stderr, "Помилка: невідомий режим %q (допустимо: online або offline)\n", mode)
		return exitUsageError
	}

	if provided["save"] && strings.TrimSpace(savePath) == "" {
		fmt.Fprintln(stderr, "Помилка: явно переданий шлях --save не може бути порожнім")
		return exitUsageError
	}
	if provided["input"] && strings.TrimSpace(inputPath) == "" {
		fmt.Fprintln(stderr, "Помилка: явно переданий шлях --input не може бути порожнім")
		return exitUsageError
	}
	if provided["report"] && strings.TrimSpace(reportPath) == "" {
		fmt.Fprintln(stderr, "Помилка: явно переданий шлях --report не може бути порожнім")
		return exitUsageError
	}

	var series analyzer.PopulationSeries
	var dataSource string
	var collectedAt string
	var usedSeed *int64

	if mode == "online" {
		if provided["input"] {
			fmt.Fprintln(stderr, "Помилка: прапорець --input заборонений у режимі online")
			return exitUsageError
		}
		if !provided["count"] {
			fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --count не вказано")
			return exitUsageError
		}
		if !provided["subject"] {
			fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --subject не вказано")
			return exitUsageError
		}
		if count < analyzer.MinSampleSize || count > analyzer.MaxSampleSize {
			fmt.Fprintf(stderr, "Помилка: значення --count має бути від %d до %d включно (отримано %d)\n",
				analyzer.MinSampleSize, analyzer.MaxSampleSize, count)
			return exitUsageError
		}

		cleanSubject := strings.TrimSpace(subject)
		if cleanSubject == "" {
			fmt.Fprintln(stderr, "Помилка: значення --subject не може бути порожнім")
			return exitUsageError
		}
		if utf8.RuneCountInString(cleanSubject) > maxSubjectLen {
			fmt.Fprintf(stderr, "Помилка: довжина --subject перевищує %d символів\n", maxSubjectLen)
			return exitUsageError
		}

		if provided["save"] && provided["report"] && sameTargetPath(savePath, reportPath) {
			fmt.Fprintln(stderr, "Помилка: шляхи --save та --report не можуть вказувати на один і той самий файл")
			return exitUsageError
		}

		if provided["seed"] {
			s := seed
			usedSeed = &s
		}

		rawValues, genErr := deps.generate(count, cleanSubject, usedSeed)
		if genErr != nil {
			fmt.Fprintf(stderr, "Помилка генератора даних: %v\n", genErr)
			return exitDataError
		}

		var err error
		series, err = analyzer.NewPopulationSeries(cleanSubject, rawValues)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка валідації отриманих даних: %v\n", err)
			return exitDataError
		}

		now := deps.now()
		dataSource = sourceGenerator
		collectedAt = now.Format(time.RFC3339)
	} else {
		// Режим offline
		for _, forbidden := range []string{"count", "subject", "seed", "save"} {
			if provided[forbidden] {
				fmt.Fprintf(stderr, "Помилка: прапорець --%s заборонений у режимі offline\n", forbidden)
				return exitUsageError
			}
		}

		if provided["report"] && sameTargetPath(inputPath, reportPath) {
			fmt.Fprintln(stderr, "Помилка: вихідний файл --report не може збігатися з вхідним файлом --input")
			return exitUsageError
		}

		ds, loadedSeries, err := loadDatasetFromFile(inputPath)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка завантаження JSON: %v\n", err)
			return exitDataError
		}
		series = loadedSeries
		dataSource = ds.Source
		collectedAt = ds.CollectedAt
		usedSeed = ds.Seed
	}

	// Спільний етап аналізу
	report, err := series.Analyze()
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу даних: %v\n", err)
		return exitDataError
	}

	// Підготовка вихідних буферів у пам'яті до будь-якого запису на диск
	var jsonBytes []byte
	if provided["save"] {
		parsedTime, _ := time.Parse(time.RFC3339, collectedAt)
		ds := buildDatasetJSON(series, parsedTime, usedSeed)
		jsonBytes, err = marshalDatasetJSON(ds)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка формування JSON: %v\n", err)
			return exitDataError
		}
	}

	var htmlBytes []byte
	if provided["report"] {
		view := buildHTMLReportView(series, report, dataSource, mode, collectedAt, deps.now(), usedSeed)
		htmlBytes, err = renderHTMLReport(deps.reportTemplate, view)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка формування HTML-звіту: %v\n", err)
			return exitDataError
		}
	}

	// Запис файлів: JSON записується першим
	jsonSaved := false
	if provided["save"] {
		if err := writeNewFile(savePath, jsonBytes); err != nil {
			fmt.Fprintf(stderr, "Помилка збереження JSON: %v\n", err)
			return exitDataError
		}
		jsonSaved = true
	}

	if provided["report"] {
		if err := writeNewFile(reportPath, htmlBytes); err != nil {
			if jsonSaved {
				fmt.Fprintf(stderr, "JSON-набір успішно збережено у %q, але не вдалося записати HTML-звіт: %v\n", savePath, err)
			} else {
				fmt.Fprintf(stderr, "Помилка збереження HTML-звіту: %v\n", err)
			}
			return exitDataError
		}
	}

	printReport(stdout, report)
	if jsonSaved {
		fmt.Fprintf(stdout, "\nJSON-набір збережено: %s\n", savePath)
	}
	if provided["report"] {
		fmt.Fprintf(stdout, "HTML-звіт створено: %s\n", reportPath)
	}

	return exitSuccess
}
func sameTargetPath(pathA, pathB string) bool {
	absA, errA := filepath.Abs(pathA)
	absB, errB := filepath.Abs(pathB)
	if errA != nil || errB != nil {
		return filepath.Clean(pathA) == filepath.Clean(pathB)
	}
	return absA == absB
}
func printReport(w io.Writer, r analyzer.AnalysisReport) {
	fmt.Fprintf(w, "Країна: %s\n", r.Country)
	fmt.Fprintf(w, "Кількість значень: %d\n", r.Count)
	fmt.Fprintf(w, "Сума (тис. осіб): %d\n", r.Sum)
	fmt.Fprintf(w, "Мінімум (тис. осіб): %d\n", r.Min)
	fmt.Fprintf(w, "Максимум (тис. осіб): %d\n", r.Max)
	fmt.Fprintf(w, "Середнє (тис. осіб): %.2f\n\n", r.Average)
	fmt.Fprintln(w, "Розподіл за категоріями:")
	for _, cat := range r.Categories {
		fmt.Fprintf(w, "  %s: %d\n", cat.Name, cat.Count)
	}
	fmt.Fprintln(w, "\nПовторювані значення:")
	if len(r.Duplicates) == 0 {
		fmt.Fprintln(w, "  Повторів не знайдено")
	} else {
		for _, dup := range r.Duplicates {
			fmt.Fprintf(w, "  %d тис. осіб — %d раз(ів)\n", dup.Value, dup.Count)
		}
	}
}
func runCompare(args []string, stdout, stderr io.Writer) int {
	_ = stdout

	fs := flag.NewFlagSet("compare", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var firstPath string
	var secondPath string
	var outPath string
	var overwrite bool

	fs.StringVar(&firstPath, "first", "", "шлях до першого JSON-набору")
	fs.StringVar(&secondPath, "second", "", "шлях до другого JSON-набору")
	fs.StringVar(&outPath, "out", "", "шлях до вихідного JSON-звіту")
	fs.BoolVar(&overwrite, "overwrite", false, "перезаписати вихідний файл, якщо він уже існує")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitSuccess
		}
		return exitUsageError
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "Помилка: зайві позиційні аргументи: %v\n", fs.Args())
		return exitUsageError
	}
	if strings.TrimSpace(firstPath) == "" || strings.TrimSpace(secondPath) == "" || strings.TrimSpace(outPath) == "" {
		fmt.Fprintln(stderr, "Помилка: прапорці --first, --second та --out є обов'язковими")
		return exitUsageError
	}

	if err := compareSavedDatasets(firstPath, secondPath, outPath, overwrite); err != nil {
		fmt.Fprintf(stderr, "Помилка порівняння наборів: %v\n", err)
		return exitDataError
	}
	return exitSuccess
}
