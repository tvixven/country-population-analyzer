package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testDeps(gen generatorFunc) appDeps {
	fixedTime := time.Date(2026, 9, 21, 12, 0, 0, 0, time.UTC)
	return appDeps{
		generate: gen,
		now: func() time.Time {
			return fixedTime
		},
		reportTemplate: embeddedReportTemplate,
	}
}

func TestOnlineToOfflineCycleAndNoGeneratorCall(t *testing.T) {
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "dataset.json")
	htmlPath := filepath.Join(dir, "report.html")

	genCalls := 0
	mockGen := func(count int, subject string, seed *int64) ([]int, error) {
		genCalls++
		return []int{1000, 5000, 25000, 60000, 5000}, nil
	}

	var outOn, errOn bytes.Buffer
	codeOn := runWithDeps(
		[]string{"analyze", "--mode", "online", "--count", "5", "--subject", "Україна", "--seed", "0", "--save", jsonPath},
		&outOn, &errOn, testDeps(mockGen),
	)
	if codeOn != exitSuccess {
		t.Fatalf("очікувався код 0 в online, отримано %d: %s", codeOn, errOn.String())
	}
	if genCalls != 1 {
		t.Fatalf("генератор мав викликатися 1 раз, викликано %d", genCalls)
	}

	var outOff, errOff bytes.Buffer
	codeOff := runWithDeps(
		[]string{"analyze", "--mode", "offline", "--input", jsonPath, "--report", htmlPath},
		&outOff, &errOff, testDeps(mockGen),
	)
	if codeOff != exitSuccess {
		t.Fatalf("очікувався код 0 в offline, отримано %d: %s", codeOff, errOff.String())
	}
	if genCalls != 1 {
		t.Fatalf("в режимі offline генератор НЕ повинен викликатися (викликів: %d)", genCalls)
	}

	if !strings.Contains(outOff.String(), "Сума (тис. осіб): 96000") {
		t.Errorf("неочікуваний вивід в offline:\n%s", outOff.String())
	}

	htmlBytes, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatalf("не вдалося прочитати створений HTML: %v", err)
	}
	htmlStr := string(htmlBytes)
	for _, want := range []string{"Україна", "96000", "19200.00", "Мала країна", "Дуже велика країна", "5000"} {
		if !strings.Contains(htmlStr, want) {
			t.Errorf("у HTML-звіті відсутній очікуваний фрагмент %q", want)
		}
	}
}

func TestDefaultOfflineInputPathFromCwd(t *testing.T) {
	dir := t.TempDir()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWd) })

	mockGen := func(count int, subject string, seed *int64) ([]int, error) {
		return []int{100, 200, 300, 400, 500}, nil
	}

	var out, errBuf bytes.Buffer
	if code := runWithDeps([]string{"analyze", "--count", "5", "--subject", "Польща", "--save", "dataset.json"}, &out, &errBuf, testDeps(mockGen)); code != exitSuccess {
		t.Fatalf("помилка створення dataset.json: %v", errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := runWithDeps([]string{"analyze", "--mode", "offline"}, &out, &errBuf, testDeps(mockGen)); code != exitSuccess {
		t.Fatalf("помилка читання типового dataset.json: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "Країна: Польща") {
		t.Errorf("не прочитано дані з типового dataset.json:\n%s", out.String())
	}
}

func TestHTMLInjectionEscapingAndEdgeCases(t *testing.T) {
	dir := t.TempDir()
	htmlPath := filepath.Join(dir, "xss.html")

	maliciousSubject := `<script>document.title='НЕБЕЗПЕЧНО'</script> & <b>Тест</b>`
	mockGen := func(count int, subject string, seed *int64) ([]int, error) {
		return []int{10, 20, 30, 40, 50}, nil
	}

	var out, errBuf bytes.Buffer
	code := runWithDeps(
		[]string{"analyze", "--count", "5", "--subject", maliciousSubject, "--report", htmlPath},
		&out, &errBuf, testDeps(mockGen),
	)
	if code != exitSuccess {
		t.Fatalf("очікувався код 0, отримано %d: %s", code, errBuf.String())
	}

	htmlBytes, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatal(err)
	}
	htmlStr := string(htmlBytes)

	if strings.Contains(htmlStr, "<script>document.title=") {
		t.Fatal("ВРАЗЛИВІСТЬ XSS: тег <script> потрапив у HTML без екранування")
	}
	if !strings.Contains(htmlStr, "&lt;script&gt;") || !strings.Contains(htmlStr, "&amp; &lt;b&gt;Тест&lt;/b&gt;") {
		t.Error("очікувалося контекстне екранування спецсимволів HTML")
	}
	if !strings.Contains(htmlStr, "Повторів у наборі даних не виявлено") {
		t.Error("очікувалося явне повідомлення про відсутність повторів")
	}
}

func TestCLIValidationErrors(t *testing.T) {
	badCommands := [][]string{
		{"analyze", "--mode", "unknown", "--count", "5", "--subject", "Test"},
		{"analyze", "--mode", "online", "--count", "5", "--subject", "Test", "--input", "a.json"},
		{"analyze", "--mode", "offline", "--count", "5"},
		{"analyze", "--mode", "offline", "--subject", "Test"},
		{"analyze", "--mode", "offline", "--seed", "42"},
		{"analyze", "--mode", "offline", "--save", "out.json"},
		{"analyze", "--mode", "online", "--count", "5", "--subject", "Test", "--save", ""},
		{"analyze", "--mode", "offline", "--input", ""},
		{"analyze", "--mode", "online", "--count", "5", "--subject", "Test", "--report", ""},
		{"analyze", "--mode", "online", "--count", "5", "--subject", "Test", "--save", "same.out", "--report", "same.out"},
	}

	for _, args := range badCommands {
		var out, errBuf bytes.Buffer
		code := run(args, &out, &errBuf)
		if code != exitUsageError {
			t.Errorf("для аргументів %v очікувався код 2, отримано %d (stderr: %s)", args, code, errBuf.String())
		}
	}
}

func TestInvalidJSONFilesAndSizeLimit(t *testing.T) {
	dir := t.TempDir()

	cases := map[string]string{
		"empty":          "",
		"broken":         "{",
		"trailing_doc":   `{"schema_version":"population-dataset/v1","variant":"country-population-analyzer","subject":"UA","unit":"тис. осіб","source":"generator","collected_at":"2026-09-21T12:00:00Z","values":[1,2,3,4,5]} {}`,
		"unknown_field":  `{"schema_version":"population-dataset/v1","variant":"country-population-analyzer","subject":"UA","unit":"тис. осіб","source":"generator","collected_at":"2026-09-21T12:00:00Z","extra":1,"values":[1,2,3,4,5]}`,
		"wrong_version":  `{"schema_version":"v999","variant":"country-population-analyzer","subject":"UA","unit":"тис. осіб","source":"generator","collected_at":"2026-09-21T12:00:00Z","values":[1,2,3,4,5]}`,
		"wrong_variant":  `{"schema_version":"population-dataset/v1","variant":"other","subject":"UA","unit":"тис. осіб","source":"generator","collected_at":"2026-09-21T12:00:00Z","values":[1,2,3,4,5]}`,
		"bad_time":       `{"schema_version":"population-dataset/v1","variant":"country-population-analyzer","subject":"UA","unit":"тис. осіб","source":"generator","collected_at":"yesterday","values":[1,2,3,4,5]}`,
		"too_few_values": `{"schema_version":"population-dataset/v1","variant":"country-population-analyzer","subject":"UA","unit":"тис. осіб","source":"generator","collected_at":"2026-09-21T12:00:00Z","values":[1,2,3,4]}`,
		"count_mismatch": `{"schema_version":"population-dataset/v1","variant":"country-population-analyzer","subject":"UA","unit":"тис. осіб","source":"generator","collected_at":"2026-09-21T12:00:00Z","count":6,"values":[1,2,3,4,5]}`,
		"too_large":      strings.Repeat(" ", maxInputFileBytes+10),
	}

	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(dir, name+".json")
			if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			var out, errBuf bytes.Buffer
			code := run([]string{"analyze", "--mode", "offline", "--input", p}, &out, &errBuf)
			if code != exitDataError {
				t.Errorf("кейс %q: очікувався код 1, отримано %d", name, code)
			}
		})
	}
}

func TestNoOverwriteAndPartialSuccessOnTwoOutputs(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "existing.json")
	if err := os.WriteFile(existing, []byte("ORIGINAL"), 0o600); err != nil {
		t.Fatal(err)
	}

	mockGen := func(count int, subject string, seed *int64) ([]int, error) {
		return []int{10, 20, 30, 40, 50}, nil
	}

	var out, errBuf bytes.Buffer
	code := runWithDeps(
		[]string{"analyze", "--count", "5", "--subject", "UA", "--save", existing},
		&out, &errBuf, testDeps(mockGen),
	)
	if code != exitDataError {
		t.Fatalf("очікувався код 1 при спробі перезапису, отримано %d", code)
	}
	after, _ := os.ReadFile(existing)
	if string(after) != "ORIGINAL" {
		t.Fatalf("наявний файл було пошкоджено або перезаписано: %q", string(after))
	}

	validJSON := filepath.Join(dir, "saved.json")
	invalidHTML := filepath.Join(dir, "nonexistent_dir", "report.html")
	out.Reset()
	errBuf.Reset()
	code = runWithDeps(
		[]string{"analyze", "--count", "5", "--subject", "UA", "--save", validJSON, "--report", invalidHTML},
		&out, &errBuf, testDeps(mockGen),
	)
	if code != exitDataError {
		t.Fatalf("очікувався код 1 при невдалому записі HTML, отримано %d", code)
	}
	if _, err := os.Stat(validJSON); err != nil {
		t.Fatalf("JSON мав бути збережений першим: %v", err)
	}
	if !strings.Contains(errBuf.String(), filepath.Base(validJSON)) {

		t.Errorf("повідомлення про помилку має інформувати про вже створений JSON: %s", errBuf.String())
	}
}
