package di

import (
	"fmt"
	"reflect"
)

type factory func(*Container) (any, error)

type Container struct {
	factories map[reflect.Type]factory
	instances map[reflect.Type]any
	resolving map[reflect.Type]bool
}

func New() *Container {
	return &Container{
		factories: make(map[reflect.Type]factory),
		instances: make(map[reflect.Type]any),
		resolving: make(map[reflect.Type]bool),
	}
}

func (c *Container) Register[T any](create func(*Container) (T, error)) {
	key := reflect.TypeFor[T]()
	c.factories[key] = func(inner *Container) (any, error) {
		return create(inner)
	}
	delete(c.instances, key)
}

func (c *Container) Resolve[T any]() (T, error) {
	var zero T
	key := reflect.TypeFor[T]()
	if instance, exists := c.instances[key]; exists {
		return instance.(T), nil
	}
	create, exists := c.factories[key]
	if !exists {
		return zero, fmt.Errorf("di: тип %s не зарегистрирован", key)
	}
	if c.resolving[key] {
		return zero, fmt.Errorf("di: циклическая зависимость %s", key)
	}
	c.resolving[key] = true
	defer delete(c.resolving, key)
	instance, err := create(c)
	if err != nil {
		return zero, fmt.Errorf("di: создание %s: %w", key, err)
	}
	value, ok := instance.(T)
	if !ok {
		return zero, fmt.Errorf("di: фабрика %s вернула nil", key)
	}
	c.instances[key] = value
	return value, nil
}
