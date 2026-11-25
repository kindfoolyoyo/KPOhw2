package bootstrap_test

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kpohw2/internal/bootstrap"
)

func TestConsoleScenario(t *testing.T) {
	dir := t.TempDir()
	data := filepath.Join(dir, "book.json")
	report := filepath.Join(dir, "results.csv")
	input := strings.Join([]string{
		"1", "s1", "Анна", "1", "s2", "Борис",
		"3", "hw", "ДЗ", "10", "40", "3", "exam", "Экзамен", "20", "60",
		"5", "s1", "hw", "8", "5", "s1", "exam", "15", "9", "s1",
		"5", "s2", "hw", "12", "5", "s2", "missing", "1",
		"7", "s1", "hw", "10", "9", "s1", "8", "s1", "exam",
		"12", "2", "9", "s1", "10", "12", "1", "9", "s1",
		"2", "4", "6", "s1", "11", report, "99", "0",
	}, "\n") + "\n"
	var output bytes.Buffer
	app, err := bootstrap.Build(data, strings.NewReader(input), &output)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Run(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"7.70 / 10", "8.50 / 10", "4.00 / 10", "балл должен быть от 0 до 10", "критерий missing", "не все критерии оценены", "Ведомость экспортирована", "неизвестный пункт меню"} {
		if !strings.Contains(output.String(), want) {
			t.Fatalf("missing %q in output:\n%s", want, output.String())
		}
	}
	f, err := os.Open(report)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 3 || records[1][2] != "4.00" || records[2][2] != "0.00" {
		t.Fatalf("%v", records)
	}
	output.Reset()
	app, err = bootstrap.Build(data, strings.NewReader("9\ns1\n0\n"), &output)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Run(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "4.00 / 10") {
		t.Fatal("data did not survive restart")
	}
}

func TestEOFAndInvalidNumber(t *testing.T) {
	var output bytes.Buffer
	app, err := bootstrap.Build(filepath.Join(t.TempDir(), "book.json"), strings.NewReader("3\nc\nName\nbad\n1\n1\n"), &output)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Run(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "ожидается число") {
		t.Fatal(output.String())
	}
}
