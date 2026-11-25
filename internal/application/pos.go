package application

import (
	"errors"
	"fmt"

	"kpohw2/internal/domain"
)

type GradebookRepository interface {
	Load() (*domain.Gradebook, error)
	Save(*domain.Gradebook) error
}

type ResultRow struct {
	StudentID  string
	Name       string
	Score      float64
	Evaluated  int
	Total      int
	Calculated bool
}

type ResultsExporter interface {
	Export(path string, rows []ResultRow) error
}

type POSFacade struct {
	repository GradebookRepository
	exporter   ResultsExporter
	scoring    domain.FinalScoreService
}

func NewPOSFacade(repository GradebookRepository, exporter ResultsExporter, scoring domain.FinalScoreService) *POSFacade {
	return &POSFacade{
		repository: repository,
		exporter:   exporter,
		scoring:    scoring,
	}
}

func (p *POSFacade) update(change func(*domain.Gradebook) error) error {
	gradebook, err := p.repository.Load()
	if err != nil {
		return err
	}
	if err := change(gradebook); err != nil {
		return err
	}
	return p.repository.Save(gradebook)
}

func (p *POSFacade) AddStudent(id, name string) error {
	student, err := domain.NewStudent(domain.StudentID(id), name)
	if err != nil {
		return err
	}
	return p.update(func(gradebook *domain.Gradebook) error {
		return gradebook.AddStudent(student)
	})
}

func (p *POSFacade) AddCriterion(id, name string, maximum, weight float64) error {
	criterionWeight, err := domain.NewWeight(weight)
	if err != nil {
		return err
	}
	criterion, err := domain.NewCriterion(domain.CriterionID(id), name, maximum, criterionWeight)
	if err != nil {
		return err
	}
	return p.update(func(gradebook *domain.Gradebook) error {
		return gradebook.AddCriterion(criterion)
	})
}

func (p *POSFacade) Students() ([]domain.Student, error) {
	gradebook, err := p.repository.Load()
	if err != nil {
		return nil, err
	}
	return gradebook.Students(), nil
}

func (p *POSFacade) Criteria() ([]domain.Criterion, error) {
	gradebook, err := p.repository.Load()
	if err != nil {
		return nil, err
	}
	return gradebook.Criteria(), nil
}

func (p *POSFacade) Evaluations(id string) ([]domain.Evaluation, error) {
	gradebook, err := p.repository.Load()
	if err != nil {
		return nil, err
	}
	return gradebook.Evaluations(domain.StudentID(id))
}

func (p *POSFacade) AssignEvaluation(student, criterion string, value float64) error {
	score, err := domain.NewScore(value)
	if err != nil {
		return err
	}
	return p.update(func(gradebook *domain.Gradebook) error {
		return gradebook.AssignEvaluation(domain.StudentID(student), domain.CriterionID(criterion), score)
	})
}

func (p *POSFacade) ChangeEvaluation(student, criterion string, value float64) error {
	score, err := domain.NewScore(value)
	if err != nil {
		return err
	}
	return p.update(func(gradebook *domain.Gradebook) error {
		return gradebook.ChangeEvaluation(domain.StudentID(student), domain.CriterionID(criterion), score)
	})
}

func (p *POSFacade) CancelEvaluation(student, criterion string) error {
	return p.update(func(gradebook *domain.Gradebook) error {
		return gradebook.CancelEvaluation(domain.StudentID(student), domain.CriterionID(criterion))
	})
}

func (p *POSFacade) Result(id string, policy domain.CompletionPolicy) (domain.FinalResult, error) {
	gradebook, err := p.repository.Load()
	if err != nil {
		return domain.FinalResult{}, err
	}
	return p.scoring.Calculate(gradebook, domain.StudentID(id), policy)
}

func (p *POSFacade) Results(policy domain.CompletionPolicy) ([]ResultRow, error) {
	gradebook, err := p.repository.Load()
	if err != nil {
		return nil, err
	}
	if len(gradebook.Criteria()) == 0 {
		return nil, errors.New("рубрикатор пуст")
	}
	rows := make([]ResultRow, 0, len(gradebook.Students()))
	for _, student := range gradebook.Students() {
		result, err := p.scoring.Calculate(gradebook, student.ID(), policy)
		if err != nil && !errors.Is(err, domain.ErrIncomplete) {
			return nil, fmt.Errorf("студент %s: %w", student.ID(), err)
		}
		rows = append(rows, ResultRow{
			StudentID:  string(student.ID()),
			Name:       student.Name(),
			Score:      result.Score,
			Evaluated:  result.Evaluated,
			Total:      result.Total,
			Calculated: err == nil,
		})
	}
	return rows, nil
}

func (p *POSFacade) Export(path string, policy domain.CompletionPolicy) error {
	rows, err := p.Results(policy)
	if err != nil {
		return err
	}
	return p.exporter.Export(path, rows)
}
