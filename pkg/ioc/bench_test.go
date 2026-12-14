package ioc_test

import (
	"testing"

	"github.com/sword-demon/vtool/pkg/ioc"
)

// benchSink keeps benchmark results reachable so the compiler cannot discard
// the work being measured.
var benchSink any

// newBenchContainer registers the logger and service fixtures used by the
// benchmarks below. The container is returned before the first resolution so
// that graph validation only happens where a benchmark intends to measure it.
func newBenchContainer(b *testing.B, options ...ioc.Option) *ioc.Container {
	b.Helper()

	container := ioc.New()
	if err := container.Provide(func() *logger {
		return &logger{prefix: "bench"}
	}); err != nil {
		b.Fatalf("provide *logger: %v", err)
	}
	if err := container.Provide(func(log *logger) *service {
		return &service{logger: log}
	}, options...); err != nil {
		b.Fatalf("provide *service: %v", err)
	}
	return container
}

// BenchmarkProvide measures registration of a single constructor on a fresh
// container.
func BenchmarkProvide(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		container := ioc.New()
		if err := container.Provide(func() *logger {
			return &logger{prefix: "bench"}
		}); err != nil {
			b.Fatalf("provide *logger: %v", err)
		}
		benchSink = container
	}
}

// BenchmarkProvideAs measures registration of a constructor bound to an
// interface, which additionally checks implementation compatibility.
func BenchmarkProvideAs(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		container := ioc.New()
		if err := ioc.ProvideAs[greeter](container, func() *greeterImpl {
			return &greeterImpl{message: "bench"}
		}); err != nil {
			b.Fatalf("provide as greeter: %v", err)
		}
		benchSink = container
	}
}

// BenchmarkFirstResolve measures the cold path: container creation,
// registration, dependency graph validation and construction.
func BenchmarkFirstResolve(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		container := newBenchContainer(b)
		value, err := ioc.Resolve[*service](container)
		if err != nil {
			b.Fatalf("first resolve: %v", err)
		}
		benchSink = value
	}
}

// BenchmarkResolveSingleton measures repeated resolution of an already
// constructed singleton, the most common runtime path.
func BenchmarkResolveSingleton(b *testing.B) {
	container := newBenchContainer(b)
	if _, err := ioc.Resolve[*service](container); err != nil {
		b.Fatalf("warm up resolve: %v", err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		value, err := ioc.Resolve[*service](container)
		if err != nil {
			b.Fatalf("resolve singleton: %v", err)
		}
		benchSink = value
	}
}

// BenchmarkResolveTransient measures resolution when the service and its
// dependencies are constructed on every call.
func BenchmarkResolveTransient(b *testing.B) {
	container := newBenchContainer(b, ioc.WithLifetime(ioc.Transient))
	if _, err := ioc.Resolve[*service](container); err != nil {
		b.Fatalf("warm up resolve: %v", err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		value, err := ioc.Resolve[*service](container)
		if err != nil {
			b.Fatalf("resolve transient: %v", err)
		}
		benchSink = value
	}
}

// BenchmarkResolveInterface measures resolution of a singleton registered
// through an interface binding, including the assignability check.
func BenchmarkResolveInterface(b *testing.B) {
	container := ioc.New()
	if err := ioc.ProvideAs[greeter](container, func() *greeterImpl {
		return &greeterImpl{message: "bench"}
	}); err != nil {
		b.Fatalf("provide as greeter: %v", err)
	}
	if _, err := ioc.Resolve[greeter](container); err != nil {
		b.Fatalf("warm up resolve: %v", err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		value, err := ioc.Resolve[greeter](container)
		if err != nil {
			b.Fatalf("resolve interface: %v", err)
		}
		benchSink = value
	}
}

// BenchmarkResolveSingletonParallel measures concurrent singleton resolution to
// expose lock contention on the registry and the cached value.
func BenchmarkResolveSingletonParallel(b *testing.B) {
	container := newBenchContainer(b)
	if _, err := ioc.Resolve[*service](container); err != nil {
		b.Fatalf("warm up resolve: %v", err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(iteration *testing.PB) {
		for iteration.Next() {
			value, err := ioc.Resolve[*service](container)
			if err != nil {
				b.Errorf("resolve singleton in parallel: %v", err)
				return
			}
			benchSink = value
		}
	})
}
