package di_test

import (
	"errors"
	"testing"

	"kpohw2/internal/di"
)

type dependency struct{}

func TestLazySingletonAndDuplicate(t *testing.T) {
	c := di.New()
	calls := 0
	build := func(*di.Container) (*dependency, error) { calls++; return &dependency{}, nil }
	if err := di.Register(c, build); err != nil {
		t.Fatal(err)
	}
	if calls != 0 {
		t.Fatal("provider was not lazy")
	}
	if err := di.Register(c, build); err == nil {
		t.Fatal("duplicate accepted")
	}
	first, err := di.Resolve[*dependency](c)
	if err != nil {
		t.Fatal(err)
	}
	second, err := di.Resolve[*dependency](c)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || first != second {
		t.Fatal("not singleton")
	}
}

func TestMissingCycleAndProviderError(t *testing.T) {
	c := di.New()
	if _, err := di.Resolve[int](c); err == nil {
		t.Fatal("missing registration accepted")
	}
	if err := di.Register(c, func(c *di.Container) (int, error) { return di.Resolve[int](c) }); err != nil {
		t.Fatal(err)
	}
	if _, err := di.Resolve[int](c); err == nil {
		t.Fatal("cycle accepted")
	}
	failure := errors.New("failure")
	if err := di.Register(c, func(*di.Container) (string, error) { return "", failure }); err != nil {
		t.Fatal(err)
	}
	if _, err := di.Resolve[string](c); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if err := di.Register(c, func(*di.Container) (*dependency, error) { return nil, nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := di.Resolve[*dependency](c); err == nil {
		t.Fatal("nil dependency accepted")
	}
}
