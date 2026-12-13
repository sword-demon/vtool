package ioc

// Option configures a service registration.
type Option struct {
	lifetime Lifetime
}

// WithLifetime selects the lifecycle for a service registration.
func WithLifetime(lifetime Lifetime) Option {
	return Option{lifetime: lifetime}
}
