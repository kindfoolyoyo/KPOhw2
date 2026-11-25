package bootstrap

import (
	"io"

	"kpohw2/internal/adapters/console"
	"kpohw2/internal/adapters/csvexport"
	"kpohw2/internal/adapters/jsonstore"
	"kpohw2/internal/application"
	"kpohw2/internal/di"
	"kpohw2/internal/domain"
)

func Build(path string, input io.Reader, output io.Writer) (*console.Console, error) {
	container := di.New()

	repositoryProvider := func(*di.Container) (application.GradebookRepository, error) {
		return jsonstore.New(path), nil
	}
	if err := di.Register(container, repositoryProvider); err != nil {
		return nil, err
	}
	if err := di.Register(container, provideExporter); err != nil {
		return nil, err
	}
	if err := di.Register(container, provideScoring); err != nil {
		return nil, err
	}
	if err := di.Register(container, provideFacade); err != nil {
		return nil, err
	}

	consoleProvider := func(container *di.Container) (*console.Console, error) {
		facade, err := di.Resolve[*application.POSFacade](container)
		if err != nil {
			return nil, err
		}
		return console.New(input, output, facade), nil
	}
	if err := di.Register(container, consoleProvider); err != nil {
		return nil, err
	}
	return di.Resolve[*console.Console](container)
}

func provideExporter(*di.Container) (application.ResultsExporter, error) {
	return csvexport.Exporter{}, nil
}

func provideScoring(*di.Container) (domain.FinalScoreService, error) {
	return domain.FinalScoreService{}, nil
}

func provideFacade(container *di.Container) (*application.POSFacade, error) {
	repository, err := di.Resolve[application.GradebookRepository](container)
	if err != nil {
		return nil, err
	}
	exporter, err := di.Resolve[application.ResultsExporter](container)
	if err != nil {
		return nil, err
	}
	scoring, err := di.Resolve[domain.FinalScoreService](container)
	if err != nil {
		return nil, err
	}
	return application.NewPOSFacade(repository, exporter, scoring), nil
}
