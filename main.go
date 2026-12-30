package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/population"
	"github.com/tvixven/country-population-analyzer/analyzer"
)

const (
	appName        = "country-population-analyzer"
	appVersion     = "1.0.0"
	variantInfo    = "Аналіз чисельності населення країн (пакет population)"
	maxSubjectLen  = 100
	exitSuccess    = 0
	exitDataError  = 1
	exitUsageError = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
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
		return runAnalyze(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "Помилка: невідома підкоманда %q. Використовуйте 'help' для довідки.\n", subcommand)
		return exitUsageError
	}
}

func printHelp(w io.Writer) {
	fmt.Fprintf(w, "Програма: %s\n", appName)
	fmt.Fprintf(w, "Наскрізний варіант: %s\n\n", variantInfo)
	fmt.Fprintln(w, "Використання:")
	fmt.Fprintln(w, "  analyze --count <5..100> --subject <країна> [--seed <число>] [--summary]")
	fmt.Fprintln(w, "  help")
	fmt.Fprintln(w, "  version")
	fmt.Fprintln(w, "\nПрапорці для analyze:")
	fmt.Fprintln(w, "  --count    Кількість значень для генерації (від 5 до 100 включно, обов'язковий)")
	fmt.Fprintln(w, "  --subject  Назва країни (непорожній рядок до 100 символів, обов'язковий)")
	fmt.Fprintln(w, "  --seed     Початкове значення генератора для відтворюваності (необов'язковий)")
	fmt.Fprintln(w, "  --summary  Стислий вивід: лише країна, кількість, мінімум, максимум і середнє (необов'язковий)")
}
func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var count int
	var subject string
	var seed int64
	var summary bool

	fs.IntVar(&count, "count", 0, "кількість значень (від 5 до 100)")
	fs.StringVar(&subject, "subject", "", "предметний параметр (назва країни)")
	fs.Int64Var(&seed, "seed", 0, "seed для відтворюваної генерації (необов'язковий)")
	fs.BoolVar(&summary, "summary", false, "стислий режим виводу звіту (необов'язковий)")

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
		fmt.Fprintln(stderr, "Помилка: значення --subject не може бути порожнім після очищення пробілів")
		return exitUsageError
	}
	if utf8.RuneCountInString(cleanSubject) > maxSubjectLen {
		fmt.Fprintf(stderr, "Помилка: довжина --subject перевищує %d символів\n", maxSubjectLen)
		return exitUsageError
	}

	var rawValues []int
	var genErr error
	if provided["seed"] {
		rawValues, genErr = population.GenerateWithSeed(count, cleanSubject, seed)
	} else {
		rawValues, genErr = population.Generate(count, cleanSubject)
	}

	if genErr != nil {
		fmt.Fprintf(stderr, "Помилка генератора даних: %v\n", genErr)
		return exitDataError
	}

	series, err := analyzer.NewPopulationSeries(cleanSubject, rawValues)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка валідації отриманих даних: %v\n", err)
		return exitDataError
	}

	report, err := series.Analyze()
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу даних: %v\n", err)
		return exitDataError
	}

	printReport(stdout, report, summary)
	return exitSuccess
}

func printReport(w io.Writer, r analyzer.AnalysisReport, summary bool) {
	fmt.Fprintf(w, "Країна: %s\n", r.Country)
	fmt.Fprintf(w, "Кількість значень: %d\n", r.Count)
	fmt.Fprintf(w, "Мінімум (тис. осіб): %d\n", r.Min)
	fmt.Fprintf(w, "Максимум (тис. осіб): %d\n", r.Max)
	fmt.Fprintf(w, "Середнє (тис. осіб): %.2f\n", r.Average)
	if summary {
		return
	}

	fmt.Fprintf(w, "Сума (тис. осіб): %d\n\n", r.Sum)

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
