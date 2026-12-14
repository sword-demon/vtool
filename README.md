# Go 泛型工具库

[![CI](https://github.com/sword-demon/vtool/actions/workflows/ci.yml/badge.svg)](https://github.com/sword-demon/vtool/actions/workflows/ci.yml)

- 切片的辅助方法：添加、删除、查找、求并集、`map reduce API`
- map的辅助方法
- 扩展map的实现：接收任意类型的`HashMap, TreeMap, LinkedMap`
- List实现：`LinkedList、ArrayList和SkipList`
- Set：包括 `HashSet` 和 `TreeSet, SortedSet`
- 队列：普通队列、优先级队列
- `bean` 操作辅助类：高性能扩展的`bean copier` 机制
- 并发扩展工具：包括并发队列、并发阻塞队列、并发阻塞优先级队列
- 协程池

## 环境要求

- Go 1.27.3（见 `go.mod` 的 `go` 指令）
- CI 只在 Go 1.27.3 上验证

## 安装

```bash
go get github.com/sword-demon/vtool/...
```

## IOC 依赖注入

`pkg/ioc` 提供基于显式构造函数的依赖解析容器。构造函数参数声明服务依赖，默认使用单例生命周期，也可以为指定服务选择瞬态生命周期。容器会在首次解析前验证依赖图，并在成功后冻结注册表。

```go
container := ioc.New()

// 构造函数参数声明依赖，返回值类型即服务类型
if err := container.Provide(func() *logger { return &logger{prefix: "svc"} }); err != nil {
	log.Fatal(err)
}
if err := container.Provide(func(log *logger) *service { return &service{logger: log} }); err != nil {
	log.Fatal(err)
}

// 首次解析会校验依赖图并冻结注册表
svc, err := ioc.Resolve[*service](container)
if err != nil {
	log.Fatal(err)
}
```

| API | 说明 |
| --- | --- |
| `ioc.New()` | 创建一个空容器 |
| `(*Container).Provide(constructor, opts...)` | 按构造函数的返回类型注册服务 |
| `ioc.ProvideAs[T](container, constructor, opts...)` | 注册构造函数，并把结果暴露为接口 `T` |
| `ioc.Resolve[T](container)` | 按类型解析服务，首次解析校验整张依赖图 |
| `ioc.WithLifetime(ioc.Singleton \| ioc.Transient)` | 选择生命周期，默认 `Singleton` |

返回值与生命周期：

- 构造函数必须返回服务，可选返回第二个 `error`：`func(...) T` 或 `func(...) (T, error)`。
- `Singleton` 在首次构造成功后复用同一值；`Transient` 每次解析都重新构造。
- 可预见的失败通过 `ErrInvalidConstructor`、`ErrDuplicateService`、`ErrMissingDependency`、`ErrDependencyCycle`、`ErrContainerFrozen`、`ErrInvalidBinding`、`ErrMissingService`、`ErrInvalidLifetime` 暴露，均可用 `errors.Is` 判断。

限制：构造函数只能通过参数声明依赖，不能在闭包内对同一容器再调用 `Resolve`，否则会在图校验阶段报错。上面的 `logger`、`service` 是示意类型，`log` 指标准库 `log`。

完整接入方式见 [Gin 示例](examples/ioc-gin/main.go)，或运行 `go test ./pkg/ioc` 查看注册、解析与生命周期的测试。

## 基准测试

`pkg/ioc` 带有基准测试，覆盖注册与解析的关键路径：

| 基准 | 测量内容 |
| --- | --- |
| `BenchmarkProvide` | 单个构造函数的注册开销 |
| `BenchmarkProvideAs` | 接口绑定注册（额外做接口兼容校验） |
| `BenchmarkFirstResolve` | 建容器、注册、依赖图校验、构造的冷路径 |
| `BenchmarkResolveSingleton` | 已构造单例的重复解析 |
| `BenchmarkResolveTransient` | 每次解析都构造服务及其依赖 |
| `BenchmarkResolveInterface` | 经接口绑定解析（含可赋值校验） |
| `BenchmarkResolveSingletonParallel` | 并发解析单例，观察锁竞争 |

运行方式：

```bash
make bench                                  # 等价于 go test -bench=. -benchmem ./...
go test -bench=. -benchmem ./pkg/ioc        # 只跑 IOC 包的基准
```

CI 在 push 到 `main` 时运行基准，并把结果发布到 [基准图表](https://sword-demon.github.io/vtool/dev/bench/)；PR 只跑测试，不跑基准。

## 开发

```bash
make help     # 列出全部目标
make test     # go test -v ./...
make bench    # 运行基准测试
make fmt      # go fmt
make vet      # go vet
make lint     # golangci-lint
make check    # fmt + vet + lint
```

CI（`.github/workflows/ci.yml`）在 push 与 PR 时执行：

| Job | 内容 |
| --- | --- |
| Test | `go test -race -coverprofile` 并上传 Codecov |
| Lint | `golangci-lint run` |
| Security | `gosec` 扫描 `pkg/ioc` 与 `examples/ioc-gin` |
| Build | ubuntu / windows / macos 三平台 `go build` |
| Dependencies | 用 `go list` 枚举依赖清单 |
| Benchmarks | 仅 push 到 `main` 时运行，结果推送到 `gh-pages` |

## 目录结构

```
pkg/ioc/           IOC 依赖注入容器
internal/          bean、list、maps、mapx、queue、set、slice 的实现
examples/ioc-gin/  IOC + Gin 的接入示例
bean/ list/ mapx/ queue/ sets/ slice/   顶层包装包（转发到 internal）
docs/plans/        设计计划文档
```

## 贡献

开发规范见 [CONTRIBUTING.md](CONTRIBUTING.md)，linter 配置说明见 [LINTER.md](LINTER.md)。
