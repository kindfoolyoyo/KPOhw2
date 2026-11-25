package domain

import "errors"

type CompletionPolicy interface {
	Check(evaluated, total int) error
}

type MissingAsZero struct{}

func (MissingAsZero) Check(evaluated, total int) error { return nil }

type RequireComplete struct{}

func (RequireComplete) Check(evaluated, total int) error {
	if evaluated != total {
		return ErrIncomplete
	}
	return nil
}

type FinalResult struct {
	Score     float64
	Evaluated int
	Total     int
}

type FinalScoreService struct{}

func (FinalScoreService) Calculate(gradebook *Gradebook, id StudentID, policy CompletionPolicy) (FinalResult, error) {
	evaluations, err := gradebook.Evaluations(id)
	if err != nil {
		return FinalResult{}, err
	}
	criteria := gradebook.Criteria()
	result := FinalResult{Evaluated: len(evaluations), Total: len(criteria)}
	if len(criteria) == 0 {
		return result, errors.New("нельзя рассчитать итог: рубрикатор пуст")
	}
	if policy == nil {
		return result, errors.New("политика расчёта не задана")
	}
	if err := policy.Check(result.Evaluated, result.Total); err != nil {
		return result, err
	}
	scores := make(map[CriterionID]float64, len(evaluations))
	for _, evaluation := range evaluations {
		scores[evaluation.criterion] = evaluation.score.value
	}
	totalWeight := 0.0
	for _, criterion := range criteria {
		totalWeight += criterion.weight.value
	}
	for _, criterion := range criteria {
		normalizedScore := scores[criterion.id] / criterion.maximum
		normalizedWeight := criterion.weight.value / totalWeight
		result.Score += normalizedScore * normalizedWeight
	}
	if result.Score > 1 {
		result.Score = 1
	}
	result.Score *= 10
	return result, nil
}
