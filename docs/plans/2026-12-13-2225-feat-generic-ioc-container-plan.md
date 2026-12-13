---
title: Generic IOC Container - Plan
type: feat
date: 2026-12-13
deepened: 2026-12-13
topic: generic-ioc-container
artifact_contract: ce-unified-plan/v1
artifact_readiness: implementation-ready
product_contract_source: ce-brainstorm
execution: code
---

# Generic IOC Container - Plan

## Goal Capsule

- **目标：** Go 开发者可以通过轻量、可复用的 IOC 包组装服务依赖，并将解析出的服务用于 Web 应用。
- **方式：** 通过显式构造函数注册来构建框架无关的 `pkg/ioc` 容器（产品约定见 Product Contract，技术依据见 KTD2）。
- **产品约定：** 本文的 Product Contract 定义首版范围，Implementation Units 定义实现路径。主要使用者是将该包集成到个人及未来 Go 项目的仓库所有者。
- **待解决阻塞项：** 无。具体 API 名称和实现细节留给实现阶段根据实际类型行为确定。

---

---

## Product Contract

### Summary

提供一个面向 Go 服务的轻量、框架无关 IOC 容器。依赖构造、生命周期、失败行为和测试均清晰可查，既适合实际项目复用，也能作为开源作品展示。

### Problem Frame

仓库是一个 Go 工具库，现有功能涵盖通用集合、bean 拷贝和并发工具，目前没有 IOC 包。仓库所有者希望实现一个可复用且能体现 Go 工程能力的开源项目，也计划在未来的 Go 项目中使用。

使用者需要将解析出的服务接入常见 Web 和微服务框架。让应用自行完成框架集成，可使同一个容器用于框架选择不同的项目。

### Key Decisions

- **轻量依赖容器**（session-settled: user-directed — 选择轻量容器而非应用生命周期管理 — 首版聚焦可复用的依赖组装）。
- **框架无关集成**治理 R7、R8（session-settled: user-approved — 选择调用方接入，而非内置框架包 — 调用方可以将同一服务接入自行选择的框架）。
- **显式构造函数注册与每种服务类型单实现**约束 R2、R3 和 R5（session-settled: user-approved — 选择该方向而非字段注入或多实现、命名实现 — 聚焦的首版更易理解和测试）。实现规划阶段可细化具体 API。

### Requirements

**包与依赖构造**

- R1. IOC 库可作为仓库 `pkg/` 下的公开 Go 包导入，并提供说明公开用法的包文档。
- R2. 调用方注册显式构造函数，容器在构造所请求的服务时解析其声明的依赖。
- R3. 首版每种服务类型最多注册一个实现，并允许将具体实现绑定到接口服务类型。

**生命周期与失败行为**

- R4. 调用方可为注册服务选择单例或瞬态生命周期。单例在成功构造后共享，瞬态服务在每次解析时重新构造。
- R5. 对重复注册、依赖缺失、依赖循环和构造函数失败，容器返回可用于定位问题的错误。
- R6. 并发解析服务是安全的，包括单例初始化与复用。

**框架接入与验证**

- R7. 应用可解析 handler、中间件及其他服务并将它们交给所选 Web 或微服务框架，无需 IOC 包接管框架启停。
- R8. 仓库提供可运行示例，展示解析出的依赖如何用于常见 Web 或微服务框架。具体示例框架和数量在实现规划阶段确定。
- R9. 包测试覆盖注册与解析、嵌套依赖、接口绑定、两种生命周期、并发单例初始化、依赖缺失、重复注册、依赖循环及构造函数失败。

### Key Flows

- F1. 注册并解析服务
  - **触发：** 应用在启动时组装依赖。
  - **步骤：** 调用方注册构造函数和生命周期，然后请求服务。容器解析所需依赖、构造服务，并返回服务或相应错误。
  - **结果：** 调用方可以将服务提供给应用或框架。
  - **覆盖：** R2、R4、R5、R7
- F2. 并发解析服务
  - **触发：** 多个 goroutine 请求共享同一单例依赖的服务。
  - **步骤：** 容器协调单例构造，并向并发调用方提供共享实例。瞬态注册则在每次解析时创建独立实例。
  - **结果：** 并发调用方获得符合生命周期约定的依赖，且不会产生数据竞争。
  - **覆盖：** R4、R6

### Acceptance Examples

- AE1. **覆盖 R4。** 给定一个已注册的单例依赖和依赖它的服务，当多次解析该服务时，每个服务实例都收到同一个单例实例。
- AE2. **覆盖 R4。** 给定一个瞬态注册，当多次解析时，每次解析都会构造新实例。
- AE3. **覆盖 R5。** 给定一个依赖未注册服务的构造函数，当解析该服务时，容器返回指出缺失依赖的错误。
- AE4. **覆盖 R5。** 给定两个互相依赖的服务，当解析其中任一服务时，容器返回循环依赖错误，不会无限递归。
- AE5. **覆盖 R5。** 给定一个已注册服务类型，当调用方再次为该类型注册实现时，容器返回重复注册错误。
- AE6. **覆盖 R5。** 给定一个返回错误的构造函数，当解析其服务时，调用方收到能标识失败服务并保留底层原因的错误。
- AE7. **覆盖 R6。** 给定一个带单例依赖的服务的并发请求，当请求完成时，单例只构造一次，且测试可通过 Go 竞态检测器。

### Success Criteria

- Go 开发者无需了解本次对话，仅阅读包文档和可运行的框架示例即可理解公开用法。
- 包测试验证文档约定的生命周期及错误行为，并可通过 `go test -race` 检查并发解析。
- 调用方能够将解析结果接入 Web 框架，同时 IOC 包保持对具体框架无依赖。

### Scope Boundaries

- **后续考虑：** 同一服务类型的多实现、命名实例和基于反射的字段注入。
- **首版范围之外：** 由框架级 IOC 库负责应用启停生命周期。

### Dependencies / Assumptions

- 除非实现规划发现项目已有兼容性要求，现有 Go 1.23 版本作为兼容基线。
- 提供至少一个常见框架的接入示例有助于展示用法，具体框架及示例数量留待实现规划确定。
- 显式构造函数注册和每种类型单实现是用户同意继续采用的首版假设，实现规划可细化 API 但需保留已确认的范围。

### Sources / Research

- `go.mod` 指定模块 `github.com/sword-demon/vtool`、Go 1.23，并包含现有 `testify` 测试依赖。
- `README.md` 将仓库描述为包含集合、bean 拷贝和并发工具的 Go 工具库。
- 对仓库的检索未发现现有 IOC 或依赖注入包。

---

## Planning Contract

### Product Contract Preservation

Product Contract unchanged.

### Key Technical Decisions

- KTD1. **直接在公开包实现容器。** 新增的 IOC 是独立的公开能力。仓库现有公开包采用顶层包转发到 `internal/` 实现的方式，但本容器不需要兼容已有内部消费者，直接在 `pkg/ioc` 实现可避免无收益的包装层。
- KTD2. **运行时反射解析显式构造函数**（Governs R2、R3、R5）。注册函数的参数类型表达依赖，容器根据参数类型构造依赖，再调用构造函数。限制为非变参函数，并只接受一个服务结果或一个服务结果加 `error`，让签名检查和错误定位保持明确。
- KTD3. **首次解析时校验并冻结依赖图**（Governs R5、R6）。注册操作完成后，第一次解析会验证所有服务绑定、缺失依赖和循环。校验成功后注册表冻结，后续注册返回错误，之后的解析可并发共享稳定的依赖图。这避免额外要求调用方记住一个单独校验步骤。
- KTD4. **容器运行时只依赖 Go 标准库。** 使用仓库已有的 `testify` 编写测试。框架示例选择 Gin v1.10.1，该版本的 Go 指令为 1.20，符合模块声明的 Go 1.23。示例用于展示与具体框架的组合，不形成 IOC 核心依赖。

### High-Level Technical Design

```mermaid
flowchart LR
    A[Register constructors and lifetimes] --> B[First service resolution]
    B --> C[Validate service types and dependency graph]
    C -->|invalid| D[Return registration or graph error]
    C -->|valid| E[Freeze container]
    E --> F[Resolve constructor parameters by type]
    F --> G[Construct dependency graph]
    G --> H{Lifetime}
    H -->|singleton| I[Reuse successful instance]
    H -->|transient| J[Construct for this resolution]
    I --> K[Return typed service]
    J --> K
```

### Assumptions

- 第一次服务解析触发依赖图校验。校验失败时允许补充注册后重试。校验成功后冻结容器，后续服务注册返回错误。
- 单例只缓存成功的构造结果。构造函数返回错误时，当前解析返回该错误，后续解析可以重试该构造函数。
- 构造函数通过返回的 `error` 报告构造失败。容器不承诺接管构造函数主动触发的 panic。
- 构造函数通过参数声明全部服务依赖，不得在闭包中重入同一个容器调用 `Resolve`。
- 示例固定 Gin v1.10.1，以保持现有 Go 1.23 模块兼容。后续更换 Gin 版本需要重新核对其最低 Go 版本。

### Risks & Dependencies

- 动态构造函数调用需要在注册时校验签名，并在构造时检查每个依赖值是否可以赋给目标参数和服务类型。错误应包含涉及的服务类型，原始构造错误应可通过标准库错误链检查。
- 同步单例构造时不能在持有全局容器锁的情况下运行用户构造函数。实现应以每个服务注册项独立协调单例初始化，避免无关服务构造相互阻塞。
- 依赖图冻结使容器适合在应用组装阶段注册、校验，然后在请求处理阶段并发解析。该包不提供请求级作用域或资源关闭管理。
- Gin 示例增加示例代码所需依赖，并需锁定与 Go 1.23 兼容的版本。容器包本身只使用标准库。

### Sources / Research

- `bean/copier.go` 和 `queue/queue.go` 展示现有公开包如何暴露 API；本计划按用户要求在 `pkg/ioc` 提供新公开包。
- `internal/bean/copier_test.go` 和 `internal/slice/add_test.go` 展示现有测试使用同目录 `_test.go` 文件与 `testify`。
- Gin v1.10.1 的 `go.mod` 声明 Go 1.20，官方文档展示通过 `Use` 添加中间件并注册 handler 的方式。https://github.com/gin-gonic/gin/blob/v1.10.1/go.mod https://github.com/gin-gonic/gin/blob/v1.10.1/docs/doc.md
- Go `reflect` 文档定义了运行时检查函数签名、构造调用参数和调用函数的 API。https://pkg.go.dev/reflect
- Uber Dig 文档展示了构造函数参数声明依赖、构造结果按需提供以及依赖图循环检测的常见容器模型。本计划沿用该领域惯例的核心部分，不复制其多结果、命名与分组能力。https://pkg.go.dev/go.uber.org/dig

## Output Structure

```text
pkg/ioc/
  doc.go
  container.go
  constructor.go
  errors.go
  options.go
  container_test.go
  example_test.go
examples/ioc-gin/
  main.go
  main_test.go
```

该结构用于展示主要交付面。实现可按代码清晰度调整内部文件拆分，同时保持公开包路径 `pkg/ioc` 和逐单元测试覆盖。

## Implementation Units

### U1. 注册并校验构造函数图

- **Goal:** 提供公开容器、生命周期注册选项、接口绑定、构造函数签名验证和首次解析时的依赖图校验。
- **Requirements:** R1、R2、R3、R5。遵循治理 R2、R3、R5 的 Product Contract 决定。
- **Dependencies:** 无。
- **Files:** `pkg/ioc/container.go`, `pkg/ioc/constructor.go`, `pkg/ioc/errors.go`, `pkg/ioc/options.go`, `pkg/ioc/container_test.go`。
- **Approach:** 使用服务类型作为注册键。注册函数的参数构成依赖边。支持将构造结果绑定至一个接口类型。校验只接受非变参构造函数，其返回值为单个服务，或单个服务加 `error`。重复绑定在注册时失败。第一次解析前验证缺失依赖与循环，发现错误后不开始构造。验证成功后冻结注册表。
- **Patterns to follow:** Go 1.23 模块约定；顶层公开 API 使用清楚的包文档和 Go 命名风格。对外合同测试放在 `package ioc_test`，与现有测试的断言风格保持一致。
- **Test scenarios:**
  - 注册零参数构造函数后，首次按服务类型解析会完成依赖图校验并返回构造结果。
  - 注册一个依赖另一服务的构造函数后，首次解析按依赖顺序构造服务。
  - 将具体构造结果绑定到接口类型后，按接口类型解析得到该实现。
  - 对 nil、非函数、变参、无服务结果、多结果及错误位置不合法的构造函数，注册返回包含原因的错误。
  - 对相同服务类型重复注册，注册返回重复绑定错误且原有注册仍有效。
  - 当构造参数没有相应服务注册时，首次解析返回缺失依赖及其所属构造服务类型，并且不调用构造函数。
  - 当两项或多项注册形成直接或间接循环时，首次解析返回循环路径，并且不调用构造函数。
  - 首次解析成功后尝试再次注册，返回容器已冻结错误。
- **Verification:** 公开 API 测试能从外部包导入并使用容器，错误可区分重复注册、缺失依赖和循环依赖。

### U2. 实现生命周期与并发解析

- **Goal:** 解析已校验依赖图并执行构造函数，保证单例及瞬态生命周期与并发行为符合约定。
- **Requirements:** R2、R4、R5、R6、R9。保持 KTD2、KTD3，并遵循治理 R2、R3、R5 的 Product Contract 决定。
- **Dependencies:** U1。
- **Files:** `pkg/ioc/container.go`, `pkg/ioc/constructor.go`, `pkg/ioc/errors.go`, `pkg/ioc/container_test.go`。
- **Approach:** 按构造函数参数顺序解析服务并调用经 KTD3 校验的构造函数。单例注册项仅在成功构造后发布缓存值，并允许构造失败后重试。瞬态注册项每次解析都构造新值。单例协调状态局限在对应服务项，不持有全局注册表锁执行用户代码。构造错误包装服务类型信息并保留底层错误。
- **Test scenarios:**
  - 解析具有嵌套依赖的服务时，依赖按构造函数要求传入且返回最终服务。
  - 多次解析含单例依赖的服务时，各服务得到同一依赖实例。**覆盖 AE1。**
  - 多次解析瞬态服务时，每次都得到独立实例。**覆盖 AE2。**
  - 并发解析同一服务时，单例构造函数在成功路径恰好执行一次，并发调用均取得同一实例。**覆盖 F2、AE7。**
  - 并发解析互不相关的单例时，一个缓慢构造函数不会阻塞另一个服务的构造。
  - 单例构造第一次返回错误、下一次成功时，首次解析收到原错误，后续解析成功并缓存实例。
  - 构造函数返回错误时，解析错误包含服务类型并保留可由 `errors.Is` 或 `errors.As` 检查的原始错误。**覆盖 AE6。**
  - 在已冻结容器中解析请求类型未注册的服务时，返回缺失服务错误。
  - 构造函数返回 nil interface 时，解析返回接口绑定错误。
- **Execution note:** 优先以行为测试明确反射构造和并发单例的对外合同，再完善实现。
- **Verification:** 生命周期测试、失败路径测试和并发测试通过 `go test -race`，且公共解析 API 返回具体类型。

### U3. 补充包文档与 Gin 接入示例

- **Goal:** 让 Go 服务开发者能从公开文档了解容器用法，并看到依赖解析结果如何接入常见 Web 框架。
- **Requirements:** R1、R7、R8、R9。遵循治理 R7、R8 的 Product Contract 决定。
- **Dependencies:** U1、U2。
- **Files:** `pkg/ioc/doc.go`, `pkg/ioc/example_test.go`, `examples/ioc-gin/main.go`, `examples/ioc-gin/main_test.go`, `README.md`, `go.mod`, `go.sum`。
- **Approach:** 在包文档与示例说明服务注册、首次解析时的图校验和服务解析。新增 Gin v1.10.1 示例，由 IOC 组装服务、handler 和 middleware，再传递给 Gin 路由。通过 `net/http/httptest` 检查示例响应，不启动真实监听端口。README 增加包简介和示例入口。
- **Test scenarios:**
  - Go 包示例可编译，并展示容器最短使用路径。
  - Gin 示例启动内存路由后请求示例端点，返回预期响应。
  - Gin middleware 能通过构造函数依赖得到服务，并在请求链中执行。
  - Gin 示例导入 `pkg/ioc`，其模块依赖版本可以在 Go 1.23 基线编译。
  - `go test ./...` 能在 Go 1.23 基线下编译和测试示例。
- **Verification:** 所有示例可由仓库标准 Go 构建和测试流程运行，Gin API 只出现在示例层。

## Verification Contract

| Scope | Verification | Done signal |
|---|---|---|
| IOC public package | `go test ./pkg/ioc` | 构造函数注册、图校验、依赖解析、生命周期及错误行为测试通过。 |
| IOC concurrency | `go test -race ./pkg/ioc` | 并发单例和瞬态解析测试通过竞态检测。 |
| Framework example and repository | `go test ./...` | Gin 示例及仓库所有 Go 包均通过测试。 |
| Static analysis and build | `go vet ./...` and `go build ./...` | 所有包和示例通过静态分析并成功构建。 |

## Definition of Done

- U1 至 U3 完成，且 Product Contract 的 R1 至 R9 均有实现或测试证据。
- 使用者可以导入 `pkg/ioc`，并按文档注册、校验和解析服务。
- 生命周期、接口绑定、依赖错误、循环依赖和并发单例语义均由测试覆盖。
- Gin 示例可在内存 HTTP 测试中运行，核心 IOC 包无框架依赖。
- `go test ./...`、`go test -race ./pkg/ioc`、`go vet ./...` 和 `go build ./...` 均通过。
- 删除实现期间不再需要的实验代码，最终差异只包含 IOC 功能、对应文档与发布所需内容。
