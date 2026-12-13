package ioc_test

import (
	"fmt"

	"github.com/sword-demon/vtool/pkg/ioc"
)

func ExampleContainer_Provide() {
	container := ioc.New()
	_ = container.Provide(func() *logger {
		return &logger{prefix: "api"}
	})
	_ = container.Provide(func(log *logger) *service {
		return &service{logger: log}
	})

	resolved, err := ioc.Resolve[*service](container)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(resolved.logger.prefix)
	// Output: api
}
