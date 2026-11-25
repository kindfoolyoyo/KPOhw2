package domain

import (
	"errors"
	"math"
	"strings"
)

type Student struct {
	id   StudentID
	name string
}

func NewStudent(id StudentID, name string) (Student, error) {
	name = strings.TrimSpace(name)
	if strings.TrimSpace(string(id)) == "" || name == "" {
		return Student{}, errors.New("ID и имя студента обязательны")
	}
	if string(id) != strings.TrimSpace(string(id)) {
		return Student{}, errors.New("ID студента не должен содержать пробелы по краям")
	}
	return Student{id: id, name: name}, nil
}

func (s Student) ID() StudentID { return s.id }
func (s Student) Name() string  { return s.name }

type Criterion struct {
	id      CriterionID
	name    string
	maximum float64
	weight  Weight
}

func NewCriterion(id CriterionID, name string, maximum float64, weight Weight) (Criterion, error) {
	name = strings.TrimSpace(name)
	if strings.TrimSpace(string(id)) == "" || name == "" {
		return Criterion{}, errors.New("ID и название критерия обязательны")
	}
	if string(id) != strings.TrimSpace(string(id)) {
		return Criterion{}, errors.New("ID критерия не должен содержать пробелы по краям")
	}
	if !finite(maximum) || maximum <= 0 {
		return Criterion{}, errors.New("максимум должен быть конечным положительным числом")
	}
	if _, err := NewWeight(weight.value); err != nil {
		return Criterion{}, err
	}
	return Criterion{
		id:      id,
		name:    name,
		maximum: maximum,
		weight:  weight,
	}, nil
}

func (c Criterion) ID() CriterionID  { return c.id }
func (c Criterion) Name() string     { return c.name }
func (c Criterion) Maximum() float64 { return c.maximum }
func (c Criterion) Weight() Weight   { return c.weight }

type Evaluation struct {
	student   StudentID
	criterion CriterionID
	score     Score
}

func (e Evaluation) StudentID() StudentID     { return e.student }
func (e Evaluation) CriterionID() CriterionID { return e.criterion }
func (e Evaluation) Score() Score             { return e.score }

type evaluationKey struct {
	student   StudentID
	criterion CriterionID
}

type StudentID string
type CriterionID string

type Score struct{ value float64 }

func NewScore(value float64) (Score, error) {
	if !finite(value) || value < 0 {
		return Score{}, errors.New("балл должен быть конечным неотрицательным числом")
	}
	return Score{value: value}, nil
}

func (s Score) Value() float64 { return s.value }

type Weight struct{ value float64 }

func NewWeight(value float64) (Weight, error) {
	if !finite(value) || value <= 0 {
		return Weight{}, errors.New("вес должен быть конечным положительным числом")
	}
	return Weight{value: value}, nil
}

func (w Weight) Value() float64 { return w.value }
func finite(v float64) bool     { return !math.IsNaN(v) && !math.IsInf(v, 0) }

var (
	ErrNotFound   = errors.New("объект не найден")
	ErrDuplicate  = errors.New("объект уже существует")
	ErrIncomplete = errors.New("не все критерии оценены")
)
