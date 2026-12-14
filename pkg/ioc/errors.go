package ioc

import "errors"

var (
	// ErrInvalidConstructor indicates a registration value has an unsupported constructor signature.
	ErrInvalidConstructor = errors.New("ioc: invalid constructor")
	// ErrDuplicateService indicates a service type already has a constructor registration.
	ErrDuplicateService = errors.New("ioc: duplicate service")
	// ErrMissingDependency indicates a constructor parameter has no registered service.
	ErrMissingDependency = errors.New("ioc: missing dependency")
	// ErrDependencyCycle indicates the constructor graph contains a cycle.
	ErrDependencyCycle = errors.New("ioc: dependency cycle")
	// ErrContainerFrozen indicates registration was attempted after successful graph validation.
	ErrContainerFrozen = errors.New("ioc: container is frozen")
	// ErrInvalidBinding indicates a constructor result cannot be exposed through the requested type.
	ErrInvalidBinding = errors.New("ioc: invalid interface binding")
	// ErrMissingService indicates the requested service type has no registration.
	ErrMissingService = errors.New("ioc: missing service")
	// ErrInvalidLifetime indicates a registration selected an unsupported lifetime.
	ErrInvalidLifetime = errors.New("ioc: invalid lifetime")
)
