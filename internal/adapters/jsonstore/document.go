package jsonstore

import "kpohw2/internal/domain"

type studentDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type criterionDTO struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Maximum float64 `json:"maximum"`
	Weight  float64 `json:"weight"`
}

type evaluationDTO struct {
	Student   string  `json:"student_id"`
	Criterion string  `json:"criterion_id"`
	Score     float64 `json:"score"`
}

type document struct {
	Version     int             `json:"version"`
	Students    []studentDTO    `json:"students"`
	Criteria    []criterionDTO  `json:"criteria"`
	Evaluations []evaluationDTO `json:"evaluations"`
}

func (doc document) gradebook() (*domain.Gradebook, error) {
	gradebook := domain.NewGradebook()
	for _, record := range doc.Students {
		student, err := domain.NewStudent(domain.StudentID(record.ID), record.Name)
		if err != nil {
			return nil, err
		}
		if err := gradebook.AddStudent(student); err != nil {
			return nil, err
		}
	}
	for _, record := range doc.Criteria {
		weight, err := domain.NewWeight(record.Weight)
		if err != nil {
			return nil, err
		}
		criterion, err := domain.NewCriterion(
			domain.CriterionID(record.ID),
			record.Name,
			record.Maximum,
			weight,
		)
		if err != nil {
			return nil, err
		}
		if err := gradebook.AddCriterion(criterion); err != nil {
			return nil, err
		}
	}
	for _, record := range doc.Evaluations {
		score, err := domain.NewScore(record.Score)
		if err != nil {
			return nil, err
		}
		studentID := domain.StudentID(record.Student)
		criterionID := domain.CriterionID(record.Criterion)
		if err := gradebook.AssignEvaluation(studentID, criterionID, score); err != nil {
			return nil, err
		}
	}
	return gradebook, nil
}

func newDocument(gradebook *domain.Gradebook) (document, error) {
	doc := document{
		Version:     1,
		Students:    []studentDTO{},
		Criteria:    []criterionDTO{},
		Evaluations: []evaluationDTO{},
	}
	for _, student := range gradebook.Students() {
		doc.Students = append(doc.Students, studentDTO{ID: string(student.ID()), Name: student.Name()})
		evaluations, err := gradebook.Evaluations(student.ID())
		if err != nil {
			return document{}, err
		}
		for _, evaluation := range evaluations {
			doc.Evaluations = append(doc.Evaluations, evaluationDTO{
				Student:   string(evaluation.StudentID()),
				Criterion: string(evaluation.CriterionID()),
				Score:     evaluation.Score().Value(),
			})
		}
	}
	for _, criterion := range gradebook.Criteria() {
		doc.Criteria = append(doc.Criteria, criterionDTO{
			ID:      string(criterion.ID()),
			Name:    criterion.Name(),
			Maximum: criterion.Maximum(),
			Weight:  criterion.Weight().Value(),
		})
	}
	return doc, nil
}
