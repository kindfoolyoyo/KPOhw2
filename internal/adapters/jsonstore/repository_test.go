package jsonstore_test

import (
	"os"
	"path/filepath"
	"testing"

	"kpohw2/internal/adapters/jsonstore"
	"kpohw2/internal/domain"
)

func TestRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "book.json")
	r := jsonstore.New(path)
	g, err := r.Load()
	if err != nil {
		t.Fatal(err)
	}
	s, _ := domain.NewStudent("s", "Анна")
	if err := g.AddStudent(s); err != nil {
		t.Fatal(err)
	}
	w, _ := domain.NewWeight(1)
	c, _ := domain.NewCriterion("c", "Экзамен", 10, w)
	if err := g.AddCriterion(c); err != nil {
		t.Fatal(err)
	}
	score, _ := domain.NewScore(8)
	if err := g.AssignEvaluation("s", "c", score); err != nil {
		t.Fatal(err)
	}
	if err := r.Save(g); err != nil {
		t.Fatal(err)
	}
	loaded, err := jsonstore.New(path).Load()
	if err != nil {
		t.Fatal(err)
	}
	result, err := (domain.FinalScoreService{}).Calculate(loaded, "s", domain.RequireComplete{})
	if err != nil || result.Score != 8 {
		t.Fatalf("%+v %v", result, err)
	}
	if loaded.Students()[0].Name() != "Анна" {
		t.Fatal("name lost")
	}
}

func TestRejectCorruptStorage(t *testing.T) {
	for _, data := range []string{
		`{"version":1,"students":[{"id":" s1 ","name":"Анна"}]}`,
		`{"version":1,"criteria":[{"id":" hw ","name":"ДЗ","maximum":10,"weight":1}]}`,
		`{`, `null`, `{"version":2}`, `{"version":1} {}`, `{"version":1,"unknown":1}`,
		`{"version":1,"students":[{"id":"s","name":"A"},{"id":"s","name":"B"}]}`,
		`{"version":1,"evaluations":[{"student_id":"s","criterion_id":"c","score":5}]}`,
		`{"version":1,"students":[{"id":"s","name":"A"}],"criteria":[{"id":"c","name":"C","maximum":10,"weight":1}],"evaluations":[{"student_id":"s","criterion_id":"c","score":12}]}`,
	} {
		t.Run(data, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "book.json")
			if err := os.WriteFile(path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := jsonstore.New(path).Load(); err == nil {
				t.Fatal("corrupt storage accepted")
			}
			after, _ := os.ReadFile(path)
			if string(after) != data {
				t.Fatal("corrupt file overwritten")
			}
		})
	}
}

func TestSaveFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := jsonstore.New(filepath.Join(path, "book.json")).Save(domain.NewGradebook()); err == nil {
		t.Fatal("save should fail")
	}
	data, _ := os.ReadFile(path)
	if string(data) != "keep" {
		t.Fatal("existing file changed")
	}
}
