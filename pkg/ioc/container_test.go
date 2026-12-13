package ioc_test

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/sword-demon/vtool/pkg/ioc"
)

type logger struct {
	prefix string
}

type service struct {
	logger *logger
}

type greeter interface {
	Greet() string
}

type greeterImpl struct {
	message string
}

func (g *greeterImpl) Greet() string {
	return g.message
}

type missingDependency struct{}
type stringDependency string

type cycleA struct{}
type cycleB struct{}

type invalidInterfaceBinding struct{}
type nilGreeter interface{ Greet() string }

func TestProvideAndResolveNestedDependencies(t *testing.T) {
	container := ioc.New()

	require.NoError(t, container.Provide(func() *logger {
		return &logger{prefix: "service"}
	}, ioc.WithLifetime(ioc.Singleton)))
	require.NoError(t, container.Provide(func(log *logger) *service {
		return &service{logger: log}
	}, ioc.WithLifetime(ioc.Transient)))

	first, err := ioc.Resolve[*service](container)
	require.NoError(t, err)
	second, err := ioc.Resolve[*service](container)
	require.NoError(t, err)

	assert.Equal(t, "service", first.logger.prefix)
	assert.Same(t, first.logger, second.logger)
	assert.NotSame(t, first, second)
}

func TestProvideAsBindsConcreteConstructorToInterface(t *testing.T) {
	container := ioc.New()
	require.NoError(t, ioc.ProvideAs[greeter](container, func() *greeterImpl {
		return &greeterImpl{message: "hello"}
	}, ioc.WithLifetime(ioc.Singleton)))
	require.NoError(t, container.Provide(func(greeter greeter) *service {
		return &service{logger: &logger{prefix: greeter.Greet()}}
	}))

	resolved, err := ioc.Resolve[greeter](container)
	require.NoError(t, err)
	assert.Equal(t, "hello", resolved.Greet())
	consumer, err := ioc.Resolve[*service](container)
	require.NoError(t, err)
	assert.Equal(t, "hello", consumer.logger.prefix)
}

func TestProvideRejectsInvalidConstructors(t *testing.T) {
	tests := []struct {
		name        string
		constructor any
	}{
		{name: "nil", constructor: nil},
		{name: "typed nil function", constructor: (func() *logger)(nil)},
		{name: "non-function", constructor: 42},
		{name: "variadic", constructor: func(...*logger) *service { return &service{} }},
		{name: "no service result", constructor: func() error { return nil }},
		{name: "multiple service results", constructor: func() (*logger, *service) { return nil, nil }},
		{
			name: "error is not last",
			constructor: reflect.MakeFunc(reflect.FuncOf(nil, []reflect.Type{
				reflect.TypeFor[error](),
				reflect.TypeFor[*logger](),
			}, false), func([]reflect.Value) []reflect.Value {
				return []reflect.Value{reflect.Zero(reflect.TypeFor[error]()), reflect.Zero(reflect.TypeFor[*logger]())}
			}),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			container := ioc.New()
			err := container.Provide(test.constructor)
			require.Error(t, err)
			assert.ErrorIs(t, err, ioc.ErrInvalidConstructor)
		})
	}
}

func TestProvideRejectsDuplicateServiceAndPreservesOriginal(t *testing.T) {
	container := ioc.New()
	original := &logger{prefix: "original"}

	require.NoError(t, container.Provide(func() *logger { return original }))
	err := container.Provide(func() *logger { return &logger{prefix: "replacement"} })
	require.ErrorIs(t, err, ioc.ErrDuplicateService)

	resolved, err := ioc.Resolve[*logger](container)
	require.NoError(t, err)
	assert.Same(t, original, resolved)
}

func TestResolveReportsMissingDependencyWithoutCallingConstructors(t *testing.T) {
	container := ioc.New()
	var constructorCalls atomic.Int32

	require.NoError(t, container.Provide(func(stringDependency) *service {
		constructorCalls.Add(1)
		return &service{}
	}))

	_, err := ioc.Resolve[*service](container)
	require.ErrorIs(t, err, ioc.ErrMissingDependency)
	assert.Contains(t, err.Error(), "stringDependency")
	assert.Zero(t, constructorCalls.Load())
}

func TestFailedGraphValidationCanBeRepairedBeforeContainerFreezes(t *testing.T) {
	container := ioc.New()
	require.NoError(t, container.Provide(func(stringDependency) *service { return &service{} }))

	_, err := ioc.Resolve[*service](container)
	require.ErrorIs(t, err, ioc.ErrMissingDependency)

	require.NoError(t, container.Provide(func() stringDependency { return "ready" }))
	resolved, err := ioc.Resolve[*service](container)
	require.NoError(t, err)
	assert.NotNil(t, resolved)
}

func TestResolveReportsDirectAndIndirectDependencyCycles(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*ioc.Container) error
	}{
		{
			name: "direct cycle",
			setup: func(container *ioc.Container) error {
				return container.Provide(func(*cycleA) *cycleA { return &cycleA{} })
			},
		},
		{
			name: "indirect cycle",
			setup: func(container *ioc.Container) error {
				if err := container.Provide(func(*cycleB) *cycleA { return &cycleA{} }); err != nil {
					return err
				}
				return container.Provide(func(*cycleA) *cycleB { return &cycleB{} })
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			container := ioc.New()
			require.NoError(t, test.setup(container))
			_, err := ioc.Resolve[*cycleA](container)
			require.ErrorIs(t, err, ioc.ErrDependencyCycle)
			assert.Contains(t, err.Error(), "cycleA")
		})
	}
}

func TestResolveReportsDeclaredCycleBeforeCallingConstructors(t *testing.T) {
	container := ioc.New()
	var constructorCalls atomic.Int32

	require.NoError(t, container.Provide(func(*cycleB) *cycleA {
		constructorCalls.Add(1)
		return &cycleA{}
	}))
	require.NoError(t, container.Provide(func(*cycleA) *cycleB {
		constructorCalls.Add(1)
		return &cycleB{}
	}))

	_, err := ioc.Resolve[*cycleA](container)
	require.ErrorIs(t, err, ioc.ErrDependencyCycle)
	assert.Zero(t, constructorCalls.Load())
}

func TestFirstSuccessfulResolutionFreezesRegistration(t *testing.T) {
	container := ioc.New()
	require.NoError(t, container.Provide(func() *logger { return &logger{} }))
	_, err := ioc.Resolve[*logger](container)
	require.NoError(t, err)

	err = container.Provide(func() *service { return &service{} })
	require.ErrorIs(t, err, ioc.ErrContainerFrozen)
}

func TestProvideAsRequiresImplementedInterface(t *testing.T) {
	container := ioc.New()
	err := ioc.ProvideAs[greeter](container, func() *invalidInterfaceBinding {
		return &invalidInterfaceBinding{}
	})
	require.ErrorIs(t, err, ioc.ErrInvalidBinding)
}

func TestResolvingUnregisteredTypeDoesNotFreezeContainer(t *testing.T) {
	container := ioc.New()

	_, err := ioc.Resolve[*logger](container)
	require.ErrorIs(t, err, ioc.ErrMissingService)

	require.NoError(t, container.Provide(func() *logger { return &logger{prefix: "registered later"} }))
	resolved, err := ioc.Resolve[*logger](container)
	require.NoError(t, err)
	assert.Equal(t, "registered later", resolved.prefix)
}

func TestSingletonSharesNilPointerResult(t *testing.T) {
	container := ioc.New()
	var calls atomic.Int32
	require.NoError(t, container.Provide(func() *logger {
		calls.Add(1)
		return nil
	}, ioc.WithLifetime(ioc.Singleton)))

	first, err := ioc.Resolve[*logger](container)
	require.NoError(t, err)
	second, err := ioc.Resolve[*logger](container)
	require.NoError(t, err)
	assert.Nil(t, first)
	assert.Nil(t, second)
	assert.EqualValues(t, 1, calls.Load())
}

func TestResolveReturnsErrorForNilInterfaceResult(t *testing.T) {
	container := ioc.New()
	var calls atomic.Int32
	require.NoError(t, container.Provide(func() nilGreeter {
		if calls.Add(1) == 1 {
			return nil
		}
		return &greeterImpl{message: "recovered"}
	}))

	_, err := ioc.Resolve[nilGreeter](container)
	require.ErrorIs(t, err, ioc.ErrInvalidBinding)
	resolved, err := ioc.Resolve[nilGreeter](container)
	require.NoError(t, err)
	assert.Equal(t, "recovered", resolved.Greet())
	assert.EqualValues(t, 2, calls.Load())
}

func TestResolveReportsUnknownRequestedService(t *testing.T) {
	container := ioc.New()
	_, err := ioc.Resolve[*logger](container)
	require.ErrorIs(t, err, ioc.ErrMissingService)
}

func TestSingletonConstructionFailureCanBeRetried(t *testing.T) {
	container := ioc.New()
	constructionFailure := errors.New("backend unavailable")
	var attempts atomic.Int32

	require.NoError(t, container.Provide(func() (*logger, error) {
		if attempts.Add(1) == 1 {
			return nil, constructionFailure
		}
		return &logger{prefix: "ready"}, nil
	}, ioc.WithLifetime(ioc.Singleton)))

	_, err := ioc.Resolve[*logger](container)
	require.ErrorIs(t, err, constructionFailure)
	assert.Contains(t, err.Error(), "logger")

	resolved, err := ioc.Resolve[*logger](container)
	require.NoError(t, err)
	assert.Equal(t, "ready", resolved.prefix)
	assert.EqualValues(t, 2, attempts.Load())
}

func TestConcurrentSingletonResolutionConstructsOnce(t *testing.T) {
	container := ioc.New()
	var calls atomic.Int32
	const goroutines = 32
	ready := make(chan struct{}, goroutines)
	start := make(chan struct{})
	constructorStarted := make(chan struct{})
	release := make(chan struct{})

	require.NoError(t, container.Provide(func() *logger {
		calls.Add(1)
		close(constructorStarted)
		<-release
		return &logger{prefix: "shared"}
	}, ioc.WithLifetime(ioc.Singleton)))

	results := make([]*logger, goroutines)
	errorsByIndex := make([]error, goroutines)
	var waitGroup sync.WaitGroup
	for index := range goroutines {
		waitGroup.Add(1)
		go func(index int) {
			defer waitGroup.Done()
			ready <- struct{}{}
			<-start
			results[index], errorsByIndex[index] = ioc.Resolve[*logger](container)
		}(index)
	}
	for range goroutines {
		<-ready
	}
	close(start)
	<-constructorStarted
	close(release)
	waitGroup.Wait()

	for index, err := range errorsByIndex {
		require.NoErrorf(t, err, "resolution %d", index)
		assert.Same(t, results[0], results[index])
	}
	assert.EqualValues(t, 1, calls.Load())
}

func TestIndependentSingletonsDoNotShareConstructionLock(t *testing.T) {
	container := ioc.New()
	started := make(chan struct{})
	finish := make(chan struct{})

	require.NoError(t, container.Provide(func() *logger {
		close(started)
		<-finish
		return &logger{prefix: "slow"}
	}, ioc.WithLifetime(ioc.Singleton)))
	require.NoError(t, container.Provide(func() *missingDependency {
		return &missingDependency{}
	}, ioc.WithLifetime(ioc.Singleton)))

	firstDone := make(chan error, 1)
	go func() {
		_, err := ioc.Resolve[*logger](container)
		firstDone <- err
	}()
	<-started

	second, err := ioc.Resolve[*missingDependency](container)
	require.NoError(t, err)
	assert.NotNil(t, second)
	close(finish)
	require.NoError(t, <-firstDone)
}

func TestTransientResolutionConstructsEachTime(t *testing.T) {
	container := ioc.New()
	var calls atomic.Int32

	require.NoError(t, container.Provide(func() *logger {
		return &logger{prefix: fmt.Sprint(calls.Add(1))}
	}, ioc.WithLifetime(ioc.Transient)))

	first, err := ioc.Resolve[*logger](container)
	require.NoError(t, err)
	second, err := ioc.Resolve[*logger](container)
	require.NoError(t, err)
	assert.NotSame(t, first, second)
	assert.Equal(t, "1", first.prefix)
	assert.Equal(t, "2", second.prefix)
}
