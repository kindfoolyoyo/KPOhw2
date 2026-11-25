package application_test

import (
	"errors"
	"testing"

	"kpohw2/internal/application"
	"kpohw2/internal/domain"
)

type failingRepository struct{ loadErr, saveErr error }

func (r failingRepository) Load() (*domain.Gradebook, error) { return domain.NewGradebook(), r.loadErr }
func (r failingRepository) Save(*domain.Gradebook) error     { return r.saveErr }

type unusedExporter struct{}

func (unusedExporter) Export(string, []application.ResultRow) error { return nil }
func TestRepositoryErrorsPropagate(t *testing.T) {
	failure := errors.New("storage unavailable")
	for _, r := range []failingRepository{{loadErr: failure}, {saveErr: failure}} {
		p := application.NewPOSFacade(r, unusedExporter{}, domain.FinalScoreService{})
		if err := p.AddStudent("s", "Anna"); !errors.Is(err, failure) {
			t.Fatalf("got %v", err)
		}
	}
}
