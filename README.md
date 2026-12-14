## Go泛型工具库

- 切片的辅助方法：添加、删除、查找、求并集、`map reduce API`
- map的辅助方法
- 扩展map的实现：接收任意类型的`HashMap, TreeMap, LinkedMap`
- List实现：`LinkedList、ArrayList和SkipList`
- Set：包括 `HashSet` 和 `TreeSet, SortedSet`
- 队列：普通队列、优先级队列
- `bean` 操作辅助类：高性能扩展的`bean copier` 机制
- 并发扩展工具：包括并发队列、并发阻塞队列、并发阻塞优先级队列
- 协程池

## IOC 依赖注入

`pkg/ioc` 提供基于显式构造函数的依赖解析容器。构造函数参数声明服务依赖，默认使用单例生命周期，也可以为指定服务选择瞬态生命周期。容器会在首次解析前验证依赖图，并在成功后冻结注册表。

查看 [Gin 接入示例](examples/ioc-gin/main.go)，或运行 `go test ./pkg/ioc` 查看包的注册、解析和生命周期示例。
