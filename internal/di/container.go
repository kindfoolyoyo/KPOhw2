package di

import (
	"fmt"
	"reflect"
)

type provider func(*Container) (any, error)
type Container struct {
	providers map[reflect.Type]provider
	instances map[reflect.Type]any
	resolving map[reflect.Type]bool
}

func New() *Container {
	return &Container{
		providers: make(map[reflect.Type]provider),
		instances: make(map[reflect.Type]any),
		resolving: make(map[reflect.Type]bool),
	}
}
func typeOf[T any]() reflect.Type {
	return reflect.TypeOf((*T)(nil)).Elem()
}
func Register[T any](c *Container, build func(*Container) (T, error)) error {
	key := typeOf[T]()
	if _, ok := c.providers[key]; ok {
		return fmt.Errorf("DI: %v уже зарегистрирован", key)
	}
	c.providers[key] = func(c *Container) (any, error) { return build(c) }
	return nil
}
func Resolve[T any](c *Container) (T, error) {
	var zero T
	key := typeOf[T]()
	if value, ok := c.instances[key]; ok {
		return value.(T), nil
	}
	build, ok := c.providers[key]
	if !ok {
		return zero, fmt.Errorf("DI: %v не зарегистрирован", key)
	}
	if c.resolving[key] {
		return zero, fmt.Errorf("DI: циклическая зависимость %v", key)
	}
	c.resolving[key] = true
	defer delete(c.resolving, key)
	value, err := build(c)
	if err != nil {
		return zero, err
	}
	if value == nil {
		return zero, fmt.Errorf("DI: провайдер %v вернул nil", key)
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		if reflected.IsNil() {
			return zero, fmt.Errorf("DI: провайдер %v вернул nil", key)
		}
	}
	result, ok := value.(T)
	if !ok {
		return zero, fmt.Errorf("DI: неверный тип %v", key)
	}
	c.instances[key] = result
	return result, nil
}
