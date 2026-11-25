package jsonstore

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"kpohw2/internal/domain"
)

type Repository struct{ path string }

func New(path string) *Repository { return &Repository{path: path} }

func (r *Repository) Load() (*domain.Gradebook, error) {
	data, err := os.ReadFile(r.path)
	if errors.Is(err, os.ErrNotExist) {
		return domain.NewGradebook(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("чтение ведомости: %w", err)
	}
	var doc document
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("повреждён JSON: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, errors.New("лишние данные после JSON")
	}
	if doc.Version != 1 {
		return nil, errors.New("неподдерживаемая версия ведомости")
	}
	return doc.gradebook()
}

func (r *Repository) Save(gradebook *domain.Gradebook) error {
	doc, err := newDocument(gradebook)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(r.path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".gradebook-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(append(data, '\n')); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), r.path); err != nil {
		return fmt.Errorf("сохранение ведомости: %w", err)
	}
	return nil
}
