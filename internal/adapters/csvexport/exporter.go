package csvexport

import (
	"encoding/csv"
	"os"
	"strconv"

	"kpohw2/internal/application"
)

type Exporter struct{}

func (Exporter) Export(path string, rows []application.ResultRow) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	success := false
	defer func() {
		if !success {
			file.Close()
			os.Remove(path)
		}
	}()
	writer := csv.NewWriter(file)
	if err := writer.Write([]string{"student_id", "student_name", "final_score", "evaluated_count", "criteria_count", "status"}); err != nil {
		return err
	}
	for _, row := range rows {
		score, status := "", "incomplete"
		if row.Calculated {
			score = strconv.FormatFloat(row.Score, 'f', 2, 64)
			status = "calculated"
		}
		if err := writer.Write([]string{row.StudentID, row.Name, score, strconv.Itoa(row.Evaluated), strconv.Itoa(row.Total), status}); err != nil {
			return err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	success = true
	return nil
}
