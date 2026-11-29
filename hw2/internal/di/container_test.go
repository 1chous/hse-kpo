package di_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/1chous/kpo/hw2/internal/di"
)

type dependency struct {
	value int
}

type service struct {
	dependency *dependency
}

func TestContainerBuildsAndCachesDependencyGraph(t *testing.T) {
	container := di.New()
	created := 0
	container.Register[*dependency](func(*di.Container) (*dependency, error) {
		created++
		return &dependency{value: 7}, nil
	})
	container.Register[*service](func(c *di.Container) (*service, error) {
		dep, err := c.Resolve[*dependency]()
		if err != nil {
			return nil, err
		}
		return &service{dependency: dep}, nil
	})
	first, err := container.Resolve[*service]()
	if err != nil {
		t.Fatal(err)
	}
	second, err := container.Resolve[*service]()
	if err != nil || first != second || created != 1 || first.dependency.value != 7 {
		t.Fatalf("неверная сборка или время жизни: %v", err)
	}
}

func TestContainerRejectsMissingAndCyclicDependencies(t *testing.T) {
	container := di.New()
	if _, err := container.Resolve[*service](); err == nil {
		t.Fatal("незарегистрированная зависимость принята")
	}
	container.Register[*service](func(c *di.Container) (*service, error) {
		return c.Resolve[*service]()
	})
	if _, err := container.Resolve[*service](); err == nil || !strings.Contains(err.Error(), "циклическая") {
		t.Fatalf("цикл не обнаружен: %v", err)
	}
}

func TestContainerPropagatesFailureAndCanRetry(t *testing.T) {
	container := di.New()
	failure := errors.New("ошибка фабрики")
	shouldFail := true
	container.Register[*dependency](func(*di.Container) (*dependency, error) {
		if shouldFail {
			return nil, failure
		}
		return &dependency{value: 7}, nil
	})
	if _, err := container.Resolve[*dependency](); !errors.Is(err, failure) {
		t.Fatalf("ошибка фабрики потеряна: %v", err)
	}
	shouldFail = false
	value, err := container.Resolve[*dependency]()
	if err != nil || value.value != 7 {
		t.Fatalf("неудачный Resolve запретил повторную попытку: %v", err)
	}
}
