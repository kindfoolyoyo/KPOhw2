package domain

import (
	"errors"
	"fmt"
	"sort"
)

type Rubric struct{ criteria map[CriterionID]Criterion }

func (r Rubric) Criteria() []Criterion {
	result := make([]Criterion, 0, len(r.criteria))
	for _, criterion := range r.criteria {
		result = append(result, criterion)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].id < result[j].id })
	return result
}

type RubricBuilder struct{ criteria map[CriterionID]Criterion }

func NewRubricBuilder(base Rubric) *RubricBuilder {
	b := &RubricBuilder{criteria: make(map[CriterionID]Criterion)}
	for _, criterion := range base.Criteria() {
		b.criteria[criterion.id] = criterion
	}
	return b
}

func (b *RubricBuilder) Add(criterion Criterion) error {
	if _, err := NewCriterion(criterion.id, criterion.name, criterion.maximum, criterion.weight); err != nil {
		return err
	}
	if _, ok := b.criteria[criterion.id]; ok {
		return fmt.Errorf("критерий %s: %w", criterion.id, ErrDuplicate)
	}
	b.criteria[criterion.id] = criterion
	return nil
}

func (b *RubricBuilder) Build() (Rubric, error) {
	if len(b.criteria) == 0 {
		return Rubric{}, errors.New("рубрикатор пуст")
	}
	result := Rubric{criteria: make(map[CriterionID]Criterion)}
	totalWeight := 0.0
	for id, criterion := range b.criteria {
		result.criteria[id] = criterion
		totalWeight += criterion.weight.value
	}
	if !finite(totalWeight) {
		return Rubric{}, errors.New("сумма весов слишком велика")
	}
	return result, nil
}
