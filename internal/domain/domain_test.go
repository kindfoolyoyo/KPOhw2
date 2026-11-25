package domain_test

import (
	"errors"
	"math"
	"testing"

	"kpohw2/internal/domain"
)

func book(t *testing.T) *domain.Gradebook {
	t.Helper()
	g := domain.NewGradebook()
	student, err := domain.NewStudent("s1", "Анна")
	if err != nil {
		t.Fatal(err)
	}
	if err := g.AddStudent(student); err != nil {
		t.Fatal(err)
	}
	for _, v := range []struct {
		id          string
		max, weight float64
	}{{"hw", 10, 40}, {"exam", 20, 60}} {
		w, err := domain.NewWeight(v.weight)
		if err != nil {
			t.Fatal(err)
		}
		c, err := domain.NewCriterion(domain.CriterionID(v.id), v.id, v.max, w)
		if err != nil {
			t.Fatal(err)
		}
		if err := g.AddCriterion(c); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

func score(t *testing.T, v float64) domain.Score {
	t.Helper()
	s, err := domain.NewScore(v)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestScoreBounds(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value float64
		valid bool
	}{{"zero", 0, true}, {"maximum", 10, true}, {"fraction", 3.5, true}, {"negative", -1, false}, {"above", 12, false}, {"nan", math.NaN(), false}, {"infinite", math.Inf(1), false}} {
		t.Run(tc.name, func(t *testing.T) {
			g := book(t)
			s, err := domain.NewScore(tc.value)
			if err == nil {
				err = g.AssignEvaluation("s1", "hw", s)
			}
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, err=%v", tc.valid, err)
			}
			if !tc.valid {
				values, _ := g.Evaluations("s1")
				if len(values) != 0 {
					t.Fatal("invalid evaluation was stored")
				}
			}
		})
	}
}

func TestCriterionAndBuilderInvariants(t *testing.T) {
	for _, v := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, err := domain.NewWeight(v); err == nil {
			t.Fatalf("accepted weight %v", v)
		}
		w, _ := domain.NewWeight(1)
		if _, err := domain.NewCriterion("c", "criterion", v, w); err == nil {
			t.Fatalf("accepted maximum %v", v)
		}
	}
	if _, err := domain.NewCriterion("c", "criterion", 10, domain.Weight{}); err == nil {
		t.Fatal("zero weight accepted")
	}
	b := domain.NewRubricBuilder(domain.Rubric{})
	if _, err := b.Build(); err == nil {
		t.Fatal("empty rubric accepted")
	}
	w, _ := domain.NewWeight(1)
	c, _ := domain.NewCriterion("c", "criterion", 10, w)
	if err := b.Add(c); err != nil {
		t.Fatal(err)
	}
	if err := b.Add(c); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatal(err)
	}
	rubric, err := b.Build()
	if err != nil {
		t.Fatal(err)
	}
	other, _ := domain.NewCriterion("other", "other", 10, w)
	if err := b.Add(other); err != nil {
		t.Fatal(err)
	}
	if len(rubric.Criteria()) != 1 {
		t.Fatal("builder changed existing rubric")
	}
	if err := domain.NewGradebook().AddStudent(domain.Student{}); err == nil {
		t.Fatal("zero student accepted")
	}
	if err := domain.NewGradebook().AddCriterion(domain.Criterion{}); err == nil {
		t.Fatal("zero criterion accepted")
	}
}

func TestEvaluationReferencesAndDuplicates(t *testing.T) {
	g := book(t)
	for _, tc := range []struct {
		s domain.StudentID
		c domain.CriterionID
	}{{"missing", "hw"}, {"s1", "missing"}} {
		if err := g.AssignEvaluation(tc.s, tc.c, score(t, 1)); !errors.Is(err, domain.ErrNotFound) {
			t.Fatal(err)
		}
	}
	if err := g.AssignEvaluation("s1", "hw", score(t, 8)); err != nil {
		t.Fatal(err)
	}
	if err := g.AssignEvaluation("s1", "hw", score(t, 9)); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatal(err)
	}
	if err := g.ChangeEvaluation("s1", "hw", score(t, 11)); err == nil {
		t.Fatal("invalid correction accepted")
	}
	values, _ := g.Evaluations("s1")
	if values[0].Score().Value() != 8 {
		t.Fatal("failed correction mutated gradebook")
	}
	values[0] = domain.Evaluation{}
	again, _ := g.Evaluations("s1")
	if again[0].Score().Value() != 8 {
		t.Fatal("internal slice exposed")
	}
}

func TestFinalScoreAndChanges(t *testing.T) {
	g := book(t)
	service := domain.FinalScoreService{}
	check := func(want float64) {
		t.Helper()
		result, err := service.Calculate(g, "s1", domain.MissingAsZero{})
		if err != nil || math.Abs(result.Score-want) > 1e-9 {
			t.Fatalf("got %+v, %v; want %g", result, err, want)
		}
	}
	check(0)
	if err := g.AssignEvaluation("s1", "hw", score(t, 8)); err != nil {
		t.Fatal(err)
	}
	check(3.2)
	if _, err := service.Calculate(g, "s1", domain.RequireComplete{}); !errors.Is(err, domain.ErrIncomplete) {
		t.Fatal(err)
	}
	if err := g.AssignEvaluation("s1", "exam", score(t, 15)); err != nil {
		t.Fatal(err)
	}
	check(7.7)
	if _, err := service.Calculate(g, "s1", domain.RequireComplete{}); err != nil {
		t.Fatal(err)
	}
	if err := g.ChangeEvaluation("s1", "hw", score(t, 10)); err != nil {
		t.Fatal(err)
	}
	check(8.5)
	if err := g.CancelEvaluation("s1", "exam"); err != nil {
		t.Fatal(err)
	}
	check(4)
	if err := g.CancelEvaluation("s1", "exam"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal(err)
	}
	if err := g.ChangeEvaluation("s1", "exam", score(t, 1)); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal(err)
	}
}

func TestEmptyRubric(t *testing.T) {
	g := domain.NewGradebook()
	s, _ := domain.NewStudent("s", "Name")
	_ = g.AddStudent(s)
	if _, err := (domain.FinalScoreService{}).Calculate(g, "s", domain.MissingAsZero{}); err == nil {
		t.Fatal("empty rubric accepted")
	}
}

func TestIDsRejectSurroundingWhitespace(t *testing.T) {
	weight, err := domain.NewWeight(1)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", " ", " s1", "s1 ", "\ts1", "s1\n", "\u00a0s1\u00a0"} {
		t.Run(id, func(t *testing.T) {
			if _, err := domain.NewStudent(domain.StudentID(id), "Анна"); err == nil {
				t.Fatal("invalid student ID accepted")
			}
			if _, err := domain.NewCriterion(domain.CriterionID(id), "ДЗ", 10, weight); err == nil {
				t.Fatal("invalid criterion ID accepted")
			}
		})
	}
}
