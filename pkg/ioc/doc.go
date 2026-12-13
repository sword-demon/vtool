// Package ioc constructs Go services from explicitly registered constructors.
//
// Constructors declare dependencies through their parameters. The first service
// resolution validates the complete graph and freezes registration. Services are
// singletons by default. Use WithLifetime(Transient) to construct a new service
// for each resolution. Constructors must not call Resolve on the same container.
package ioc
