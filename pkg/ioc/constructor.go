package ioc

import (
	"fmt"
	"reflect"
	"sync"
)

type registration struct {
	mu           sync.Mutex
	constructor  reflect.Value
	serviceType  reflect.Type
	dependencies []reflect.Type
	lifetime     Lifetime
	value        reflect.Value
}

// ProvideAs registers a constructor and exposes its result through interface T.
func ProvideAs[T any](container *Container, constructor any, options ...Option) error {
	constructorValue := reflect.ValueOf(constructor)
	constructorType, err := validateConstructor(constructorValue)
	if err != nil {
		return err
	}

	interfaceType := reflect.TypeFor[T]()
	if interfaceType.Kind() != reflect.Interface || !constructorType.Out(0).Implements(interfaceType) {
		return fmt.Errorf("%w: %s does not implement %s", ErrInvalidBinding, constructorType.Out(0), interfaceType)
	}
	return container.provide(constructorValue, interfaceType, options)
}

func validateConstructor(constructor reflect.Value) (reflect.Type, error) {
	if !constructor.IsValid() || constructor.Kind() != reflect.Func || constructor.IsNil() {
		return nil, fmt.Errorf("%w: expected a non-nil function", ErrInvalidConstructor)
	}

	constructorType := constructor.Type()
	if constructorType.IsVariadic() {
		return nil, fmt.Errorf("%w: variadic constructors are unsupported", ErrInvalidConstructor)
	}
	if constructorType.NumOut() != 1 && constructorType.NumOut() != 2 {
		return nil, fmt.Errorf("%w: constructor must return a service and optional error", ErrInvalidConstructor)
	}
	if constructorType.Out(0) == errorType {
		return nil, fmt.Errorf("%w: constructor must return a service before error", ErrInvalidConstructor)
	}
	if constructorType.NumOut() == 2 && constructorType.Out(1) != errorType {
		return nil, fmt.Errorf("%w: second result must be error", ErrInvalidConstructor)
	}
	return constructorType, nil
}

var errorType = reflect.TypeFor[error]()
