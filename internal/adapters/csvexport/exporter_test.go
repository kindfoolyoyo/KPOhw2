package csvexport_test

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"testing"

	"kpohw2/internal/adapters/csvexport"
	"kpohw2/internal/application"
)

func TestExport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results.csv")
	rows := []application.ResultRow{{StudentID: "s", Name: "Анна, \"А\"", Score: 7.7, Evaluated: 2, Total: 2, Calculated: true}, {StudentID: "b", Name: "Борис", Evaluated: 1, Total: 2}}
	exporter := csvexport.Exporter{}
	if err := exporter.Export(path, rows); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 3 || records[1][1] != rows[0].Name || records[1][2] != "7.70" || records[2][2] != "" || records[2][5] != "incomplete" {
		t.Fatalf("%v", records)
	}
	before, _ := os.ReadFile(path)
	if err := exporter.Export(path, nil); err == nil {
		t.Fatal("overwrote existing file")
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatal("existing file changed")
	}
}
