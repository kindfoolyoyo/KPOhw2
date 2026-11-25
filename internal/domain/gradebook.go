package domain

import (
	"fmt"
	"sort"
)

type Gradebook struct {
	students    map[StudentID]Student
	rubric      Rubric
	evaluations map[evaluationKey]Evaluation
}

func NewGradebook() *Gradebook {
	return &Gradebook{
		students:    make(map[StudentID]Student),
		evaluations: make(map[evaluationKey]Evaluation),
	}
}

func (g *Gradebook) AddStudent(student Student) error {
	if _, err := NewStudent(student.id, student.name); err != nil {
		return err
	}
	if _, ok := g.students[student.id]; ok {
		return fmt.Errorf("студент %s: %w", student.id, ErrDuplicate)
	}
	if g.students == nil {
		g.students = make(map[StudentID]Student)
	}
	g.students[student.id] = student
	return nil
}

func (g *Gradebook) AddCriterion(criterion Criterion) error {
	builder := NewRubricBuilder(g.rubric)
	if err := builder.Add(criterion); err != nil {
		return err
	}
	rubric, err := builder.Build()
	if err != nil {
		return err
	}
	g.rubric = rubric
	return nil
}

func (g *Gradebook) Students() []Student {
	result := make([]Student, 0, len(g.students))
	for _, student := range g.students {
		result = append(result, student)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].id < result[j].id })
	return result
}

func (g *Gradebook) Criteria() []Criterion {
	return g.rubric.Criteria()
}

func (g *Gradebook) Student(id StudentID) (Student, error) {
	student, ok := g.students[id]
	if !ok {
		return Student{}, fmt.Errorf("студент %s: %w", id, ErrNotFound)
	}
	return student, nil
}

func (g *Gradebook) Evaluations(id StudentID) ([]Evaluation, error) {
	if _, err := g.Student(id); err != nil {
		return nil, err
	}
	result := make([]Evaluation, 0)
	for _, evaluation := range g.evaluations {
		if evaluation.student == id {
			result = append(result, evaluation)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].criterion < result[j].criterion })
	return result, nil
}

func (g *Gradebook) validateEvaluation(studentID StudentID, criterionID CriterionID, score Score) error {
	if _, err := g.Student(studentID); err != nil {
		return err
	}
	criterion, ok := g.rubric.criteria[criterionID]
	if !ok {
		return fmt.Errorf("критерий %s: %w", criterionID, ErrNotFound)
	}
	if _, err := NewScore(score.value); err != nil {
		return err
	}
	if score.value > criterion.maximum {
		return fmt.Errorf("балл должен быть от 0 до %g", criterion.maximum)
	}
	return nil
}

func (g *Gradebook) AssignEvaluation(studentID StudentID, criterionID CriterionID, score Score) error {
	if err := g.validateEvaluation(studentID, criterionID, score); err != nil {
		return err
	}
	key := evaluationKey{student: studentID, criterion: criterionID}
	if _, ok := g.evaluations[key]; ok {
		return fmt.Errorf("оценка: %w; используйте исправление", ErrDuplicate)
	}
	if g.evaluations == nil {
		g.evaluations = make(map[evaluationKey]Evaluation)
	}
	g.evaluations[key] = Evaluation{
		student:   studentID,
		criterion: criterionID,
		score:     score,
	}
	return nil
}

func (g *Gradebook) ChangeEvaluation(studentID StudentID, criterionID CriterionID, score Score) error {
	if err := g.validateEvaluation(studentID, criterionID, score); err != nil {
		return err
	}
	key := evaluationKey{student: studentID, criterion: criterionID}
	if _, ok := g.evaluations[key]; !ok {
		return fmt.Errorf("оценка: %w", ErrNotFound)
	}
	g.evaluations[key] = Evaluation{
		student:   studentID,
		criterion: criterionID,
		score:     score,
	}
	return nil
}

func (g *Gradebook) CancelEvaluation(studentID StudentID, criterionID CriterionID) error {
	key := evaluationKey{student: studentID, criterion: criterionID}
	if _, ok := g.evaluations[key]; !ok {
		return fmt.Errorf("оценка: %w", ErrNotFound)
	}
	delete(g.evaluations, key)
	return nil
}
