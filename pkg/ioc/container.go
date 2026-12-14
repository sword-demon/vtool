// Package ioc provides a small dependency injection container for Go services.
package ioc

import (
	"fmt"
	"reflect"
	"sort"
	"sync"
)

// Lifetime controls how often a constructor runs.
type Lifetime uint8

const (
	// Singleton constructs a service once and reuses the successful value.
	Singleton Lifetime = iota
	// Transient constructs a new service for each resolution.
	Transient
)

// Container stores service constructors and resolved singleton values.
type Container struct {
	registry *registry
}

type registry struct {
	mu       sync.Mutex
	services map[reflect.Type]*registration
	frozen   bool
}

const (
	serviceVisiting uint8 = iota + 1
	serviceVisited
)

// New creates an empty dependency container.
func New() *Container {
	return &Container{registry: &registry{services: make(map[reflect.Type]*registration)}}
}

// Provide registers a constructor for its returned service type.
// Constructor parameters must declare service dependencies. Constructors must
// not call Resolve on the same container. Services are singletons by default.
// Specify WithLifetime(Transient) to construct a new value on every resolution.
func (container *Container) Provide(constructor any, options ...Option) error {
	constructorValue := reflect.ValueOf(constructor)
	constructorType, err := validateConstructor(constructorValue)
	if err != nil {
		return err
	}

	return container.provide(constructorValue, constructorType.Out(0), options)
}

// Resolve constructs or returns the service registered for type T.
// The first resolution validates the complete dependency graph and freezes registration.
func Resolve[T any](container *Container) (T, error) {
	var zero T
	if container == nil {
		return zero, fmt.Errorf("%w: nil container", ErrMissingService)
	}

	serviceType := reflect.TypeFor[T]()
	service, err := container.resolve(serviceType)
	if err != nil {
		return zero, err
	}
	if service.Kind() == reflect.Interface && service.IsNil() {
		return zero, fmt.Errorf("%w: constructor returned nil %s", ErrInvalidBinding, serviceType)
	}

	resolved, ok := service.Interface().(T)
	if !ok {
		return zero, fmt.Errorf("%w: resolved %s is not assignable to %s", ErrInvalidBinding, service.Type(), serviceType)
	}
	return resolved, nil
}

func (container *Container) provide(constructor reflect.Value, serviceType reflect.Type, options []Option) error {
	if container == nil {
		return fmt.Errorf("%w: nil container", ErrInvalidConstructor)
	}

	item := &registration{
		constructor: constructor,
		serviceType: serviceType,
		lifetime:    Singleton,
	}
	for _, option := range options {
		item.lifetime = option.lifetime
	}
	if item.lifetime != Singleton && item.lifetime != Transient {
		return fmt.Errorf("%w: %d", ErrInvalidLifetime, item.lifetime)
	}

	constructorType := constructor.Type()
	item.dependencies = make([]reflect.Type, constructorType.NumIn())
	for index := range constructorType.NumIn() {
		item.dependencies[index] = constructorType.In(index)
	}

	container.registry.mu.Lock()
	defer container.registry.mu.Unlock()
	if container.registry.frozen {
		return ErrContainerFrozen
	}
	if _, exists := container.registry.services[serviceType]; exists {
		return fmt.Errorf("%w: %s", ErrDuplicateService, serviceType)
	}
	container.registry.services[serviceType] = item
	return nil
}

func (container *Container) resolve(serviceType reflect.Type) (reflect.Value, error) {
	container.registry.mu.Lock()
	item, exists := container.registry.services[serviceType]
	if !exists {
		container.registry.mu.Unlock()
		return reflect.Value{}, fmt.Errorf("%w: %s", ErrMissingService, serviceType)
	}
	if !container.registry.frozen {
		if err := container.validateGraph(); err != nil {
			container.registry.mu.Unlock()
			return reflect.Value{}, err
		}
		container.registry.frozen = true
	}
	container.registry.mu.Unlock()
	return item.resolve(container)
}

func (item *registration) resolve(container *Container) (reflect.Value, error) {
	if item.lifetime == Transient {
		return item.construct(container)
	}

	item.mu.Lock()
	defer item.mu.Unlock()
	if item.value.IsValid() {
		return item.value, nil
	}

	value, err := item.construct(container)
	if err != nil {
		return reflect.Value{}, err
	}
	item.value = value
	return value, nil
}

func (item *registration) construct(container *Container) (reflect.Value, error) {
	arguments := make([]reflect.Value, len(item.dependencies))
	for index, dependencyType := range item.dependencies {
		dependency, err := container.resolve(dependencyType)
		if err != nil {
			return reflect.Value{}, fmt.Errorf("construct %s: %w", item.serviceType, err)
		}
		arguments[index] = dependency
	}

	results := item.constructor.Call(arguments)
	if len(results) == 2 && !results[1].IsNil() {
		constructionError, ok := results[1].Interface().(error)
		if !ok {
			return reflect.Value{}, fmt.Errorf(
				"%w: %s returned a non-error second result",
				ErrInvalidConstructor,
				item.serviceType,
			)
		}
		return reflect.Value{}, fmt.Errorf("construct %s: %w", item.serviceType, constructionError)
	}
	if results[0].Kind() == reflect.Interface && results[0].IsNil() {
		return reflect.Value{}, fmt.Errorf(
			"construct %s: %w: constructor returned nil interface",
			item.serviceType,
			ErrInvalidBinding,
		)
	}
	return results[0], nil
}

func (container *Container) validateGraph() error {
	serviceTypes := make([]reflect.Type, 0, len(container.registry.services))
	for serviceType := range container.registry.services {
		serviceTypes = append(serviceTypes, serviceType)
	}
	sort.Slice(serviceTypes, func(i, j int) bool {
		return serviceTypes[i].String() < serviceTypes[j].String()
	})

	states := make(map[reflect.Type]uint8, len(serviceTypes))
	stack := make([]reflect.Type, 0, len(serviceTypes))
	var visit func(reflect.Type) error
	visit = func(serviceType reflect.Type) error {
		if states[serviceType] == serviceVisited {
			return nil
		}
		if states[serviceType] == serviceVisiting {
			cycleStart := 0
			for index, entry := range stack {
				if entry == serviceType {
					cycleStart = index
					break
				}
			}
			cycle := append(append([]reflect.Type(nil), stack[cycleStart:]...), serviceType)
			return fmt.Errorf("%w: %s", ErrDependencyCycle, formatTypePath(cycle))
		}

		states[serviceType] = serviceVisiting
		stack = append(stack, serviceType)
		for _, dependencyType := range container.registry.services[serviceType].dependencies {
			if _, exists := container.registry.services[dependencyType]; !exists {
				return fmt.Errorf("%w: %s requires %s", ErrMissingDependency, serviceType, dependencyType)
			}
			if err := visit(dependencyType); err != nil {
				return err
			}
		}
		stack = stack[:len(stack)-1]
		states[serviceType] = serviceVisited
		return nil
	}

	for _, serviceType := range serviceTypes {
		if err := visit(serviceType); err != nil {
			return err
		}
	}
	return nil
}

func formatTypePath(path []reflect.Type) string {
	return fmt.Sprint(path)
}
