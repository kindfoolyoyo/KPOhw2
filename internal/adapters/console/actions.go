package console

import (
	"errors"
	"fmt"

	"kpohw2/internal/domain"
)

func (c *Console) addStudent() error {
	values, err := c.fields("ID студента", "Имя")
	if err != nil {
		return err
	}
	studentID, name := values[0], values[1]
	if err := c.pos.AddStudent(studentID, name); err != nil {
		return err
	}
	fmt.Fprintln(c.output, "Студент добавлен.")
	return nil
}

func (c *Console) listStudents() error {
	students, err := c.pos.Students()
	if err != nil {
		return err
	}
	if len(students) == 0 {
		fmt.Fprintln(c.output, "Студентов пока нет.")
	}
	for _, student := range students {
		fmt.Fprintf(c.output, "%s | %s\n", student.ID(), student.Name())
	}
	return nil
}

func (c *Console) addCriterion() error {
	values, err := c.fields("ID критерия", "Название", "Максимальный балл", "Вес")
	if err != nil {
		return err
	}
	maximum, err := number(values[2])
	if err != nil {
		return err
	}
	weight, err := number(values[3])
	if err != nil {
		return err
	}
	criterionID, name := values[0], values[1]
	if err := c.pos.AddCriterion(criterionID, name, maximum, weight); err != nil {
		return err
	}
	fmt.Fprintln(c.output, "Критерий добавлен.")
	return nil
}

func (c *Console) listCriteria() error {
	criteria, err := c.pos.Criteria()
	if err != nil {
		return err
	}
	if len(criteria) == 0 {
		fmt.Fprintln(c.output, "Критериев пока нет.")
	}
	for _, criterion := range criteria {
		fmt.Fprintf(c.output, "%s | %s | максимум %g | вес %g\n",
			criterion.ID(), criterion.Name(), criterion.Maximum(), criterion.Weight().Value(),
		)
	}
	return nil
}

func (c *Console) saveEvaluation(save func(studentID, criterionID string, score float64) error) error {
	values, err := c.fields("ID студента", "ID критерия", "Балл")
	if err != nil {
		return err
	}
	score, err := number(values[2])
	if err != nil {
		return err
	}
	studentID, criterionID := values[0], values[1]
	err = save(studentID, criterionID, score)
	if err != nil {
		return err
	}
	fmt.Fprintln(c.output, "Оценка сохранена.")
	return nil
}

func (c *Console) listEvaluations() error {
	id, err := c.read("ID студента: ")
	if err != nil {
		return err
	}
	evaluations, err := c.pos.Evaluations(id)
	if err != nil {
		return err
	}
	if len(evaluations) == 0 {
		fmt.Fprintln(c.output, "Оценок пока нет.")
	}
	for _, evaluation := range evaluations {
		fmt.Fprintf(c.output, "%s | %g\n", evaluation.CriterionID(), evaluation.Score().Value())
	}
	return nil
}

func (c *Console) cancelEvaluation() error {
	values, err := c.fields("ID студента", "ID критерия")
	if err != nil {
		return err
	}
	studentID, criterionID := values[0], values[1]
	if err := c.pos.CancelEvaluation(studentID, criterionID); err != nil {
		return err
	}
	fmt.Fprintln(c.output, "Оценка отменена.")
	return nil
}

func (c *Console) showResult() error {
	id, err := c.read("ID студента: ")
	if err != nil {
		return err
	}
	result, err := c.pos.Result(id, c.policy)
	if err != nil {
		return err
	}
	fmt.Fprintf(c.output, "Итог: %.2f / 10; оценено %d/%d\n", result.Score, result.Evaluated, result.Total)
	return nil
}

func (c *Console) showResults() error {
	rows, err := c.pos.Results(c.policy)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		fmt.Fprintln(c.output, "Студентов пока нет.")
	}
	for _, row := range rows {
		score := "не все критерии оценены"
		if row.Calculated {
			score = fmt.Sprintf("%.2f / 10", row.Score)
		}
		fmt.Fprintf(c.output, "%s | %s | %s | %d/%d\n", row.StudentID, row.Name, score, row.Evaluated, row.Total)
	}
	return nil
}

func (c *Console) exportResults() error {
	path, err := c.read("Путь к новому CSV-файлу: ")
	if err != nil {
		return err
	}
	if err := c.pos.Export(path, c.policy); err != nil {
		return err
	}
	fmt.Fprintln(c.output, "Ведомость экспортирована.")
	return nil
}

func (c *Console) selectPolicy() error {
	value, err := c.read("1 — пропуски дают 0, 2 — требовать все оценки: ")
	if err != nil {
		return err
	}
	switch value {
	case "1":
		c.policy = domain.MissingAsZero{}
		fmt.Fprintln(c.output, "Политика: пропуски дают нулевой вклад.")
	case "2":
		c.policy = domain.RequireComplete{}
		fmt.Fprintln(c.output, "Политика: итог только при всех оценках.")
	default:
		return errors.New("выберите 1 или 2")
	}
	return nil
}
