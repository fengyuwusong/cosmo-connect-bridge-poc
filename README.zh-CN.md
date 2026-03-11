[English](./README.md) | [中文](./README.zh-CN.md)

# Cosmo Connect Bridge PoC

这个仓库是一个最小可运行的概念验证，用来验证下面这条调用链路：

`GraphQL request -> Cosmo Router -> gRPC plugin -> ConnectRPC server`

它主要回答一个现实工程问题：当后端团队已经以 ConnectRPC 和 protobuf
为主，而当前官方实现里的 Cosmo Router 上游子图仍然是 gRPC-only 时，
是否可以通过 plugin 机制做一层协议桥接。

## 项目背景

Cosmo Router 当前已经支持 gRPC subgraph，但它的上游执行路径本质上仍然是
围绕 gRPC client 语义实现的。

而很多后端团队的现状更接近下面这种模式：

- 使用 protobuf 作为接口契约的 source of truth
- 使用 ConnectRPC 作为服务端实现技术栈
- 不希望每个后端服务都额外维护一个 GraphQL server

这就带来了一个明显的工程落差：

- Router Federation 对 GraphQL 和 gRPC upstream 的支持是成熟的
- 现有后端服务可能已经是 ConnectRPC-first
- 把每个后端都改造成 GraphQL server 成本很高
- 为了验证这个方向直接修改 Router 核心实现，PoC 成本又太重

## 项目目标

这个 PoC 主要验证以下几点：

- Cosmo Router 能否把 GraphQL operation 路由到 plugin-backed 的 gRPC datasource
- 单个 plugin 工程能否同时注册多个生成出来的 gRPC service contract
- plugin 能否把 Router 侧的 gRPC-style 调用转换成 ConnectRPC unary 请求
- header 转发和错误映射能否沉淀到共享 runtime 中
- 所有生成物能否统一落到一个目录下，并在删除后完整重建

## 实现方案

这个实现有意不修改 Cosmo Router 核心逻辑，而是把现有 plugin 边界作为协议桥接层。

整体方案分为五层：

1. GraphQL schema 和 WGC 生成链路
2. Router execution config，把 subgraph 映射到 plugin-backed 的 gRPC datasource
3. 单个 plugin binary，同时注册多个生成出来的 gRPC service
4. 基于 plugin 配置文件生成 bridge 代码
5. ConnectRPC upstream 服务仍然保持独立实现

这意味着从 Router 的视角看，它仍然是在调用 gRPC upstream；
而从后端服务的视角看，它收到的其实是 ConnectRPC 请求。

## 架构拓扑图

```mermaid
flowchart LR
  Client["GraphQL Client"]
  Router["Cosmo Router"]
  Exec["Execution Config"]
  Plugin["Single Plugin Binary"]
  Runtime["Shared Bridge Runtime"]
  Greeting["Greeting Service Adapter"]
  Parting["Parting Service Adapter"]
  Connect["ConnectRPC Server"]

  Client --> Router
  Exec --> Router
  Router --> Plugin
  Plugin --> Runtime
  Runtime --> Greeting
  Runtime --> Parting
  Greeting --> Connect
  Parting --> Connect
```

## 调用时序图

```mermaid
sequenceDiagram
  participant C as GraphQL Client
  participant R as Cosmo Router
  participant P as Plugin Process
  participant A as Service Adapter
  participant S as ConnectRPC Server

  C->>R: POST /graphql
  R->>R: Resolve field to datasource via mapping.json
  R->>P: Invoke generated gRPC method
  P->>A: Dispatch to matched service adapter
  A->>A: Copy allowed headers and build Connect request
  A->>S: Unary ConnectRPC call
  S-->>A: Protobuf response or Connect error
  A-->>P: Protobuf response or mapped gRPC status
  P-->>R: Return generated protobuf reply
  R-->>C: GraphQL JSON response
```

## 这个 PoC 验证了什么

- Cosmo Router 可以把 GraphQL operation 路由到 gRPC-style plugin
- 单个 plugin 可以同时实现多个生成出来的 gRPC service contract
- plugin 可以把调用继续转发到 ConnectRPC upstream 服务
- plugin 可以做安全的 header allowlist 转发
- plugin 可以把 ConnectRPC error 映射回 Router 可识别的 gRPC status
- 最终调用方看到的仍然是标准 GraphQL JSON 响应

## 仓库结构

- `graphql/schema/greeting.graphql`
  GraphQL 源契约
- `generated`
  所有生成出来的 proto、mapping、buf 和 router execution artifacts
- `config/connect-bridge-plugin/services.json`
  plugin 生成配置，同时描述待桥接的 service 和 smoke 示例
- `router/config`
  Cosmo Router 的 compose 配置和本地运行配置
- `cmd/connect-server`
  独立实现的最小 ConnectRPC upstream server
- `cmd/connect-bridge-plugin`
  负责把 gRPC 调用桥接到 ConnectRPC 的 Cosmo Router plugin
- `docs`
  背景、架构和 MVP 范围文档

## Bridge 行为说明

当前 plugin 在一个工程里同时实现了多个生成出来的 gRPC service：

- `greeting.v1.GreetingService`
- `parting.v1.PartingService`

当前覆盖的 GraphQL operation 包括：

- `Query.greeting`
- `Query.greetingUpper`
- `Mutation.echoGreeting`
- `Query.farewell`
- `Mutation.echoFarewell`

桥接层会在把 metadata 转发给 Connect upstream 之前先应用 header allowlist。

默认允许转发的 header：

- `authorization`
- `traceparent`
- `tracestate`
- `baggage`
- `x-request-id`
- `x-correlation-id`
- `x-b3-traceid`
- `x-b3-spanid`
- `x-b3-parentspanid`
- `x-b3-sampled`
- `x-b3-flags`

如果需要扩展 allowlist，可以设置：

```bash
export CONNECT_HEADER_ALLOWLIST='x-tenant-id,x-debug-token'
```

Connect error 会在 plugin 内部先转换成 gRPC status，再返回给 Router。
这样桥接层仍然符合 Router 当前的 gRPC datasource 契约。

## Plugin 配置驱动生成

这个仓库里自动化生成的对象是 plugin，不是业务方的 Connect server。

配置文件在：

- `config/connect-bridge-plugin/services.json`

当前配置示例：

```json
{
  "services": [
    {
      "name": "greeting",
      "protobuf_dir": "generated/services/greeting/greeting/v1"
    },
    {
      "name": "parting",
      "protobuf_dir": "generated/services/parting/parting/v1"
    }
  ],
  "examples": [
    {
      "name": "basic_query",
      "file_name": "basic_query.json",
      "payload": {
        "query": "query { greeting(name: \"Codex\") { message } }"
      }
    }
  ]
}
```

其中：

- `protobuf_dir` 指向生成出来的 protobuf 目录
- 生成器会从对应目录下的 `service.proto` 解析 `service` 和 `go_package`
- 还会进一步解析 RPC method
- 会把 smoke payload 生成到 `generated/examples`
- 会把 README 用的命令片段生成到 `generated/docs/smoke-examples.md`
- 最终自动生成 plugin bridge 代码

生成后的代码位于：

- `generated/app/pluginbridge/plugin_gen.go`

生成出来的 smoke payload 位于：

- `generated/examples/basic_query.json`
- `generated/examples/full_query.json`
- `generated/examples/full_mutation.json`
- `generated/examples/error_query.json`

运行时 `cmd/connect-bridge-plugin/main.go` 只负责：

- 初始化共享 HTTP client 和 header forwarder
- 调用生成出来的 bridge 注册代码
- 启动 gRPC-compatible plugin

这样做的好处是：

- plugin 装配不再写死在 `main.go`
- 新增 service 时，主要改配置和 protobuf 目录
- 删除 `generated/` 后仍然可以通过 `make gen` 全量恢复

而 Connect server 则刻意保持独立实现，这样业务方仍然可以按自己的方式实现和启动服务，
不会被这个生成器绑定。

## 快速开始

执行命令前，先切到一致的 Go toolchain：

```bash
source ~/.gvm/scripts/gvm
gvm use go1.24.1
```

1. 生成代码和 router config：

```bash
make gen
```

2. 构建二进制：

```bash
make build
```

3. 启动 Connect server：

```bash
make run-connect-server
```

4. 在另一个终端启动 Cosmo Router：

```bash
make run-router
```

5. 在另一个终端发送 GraphQL 请求：

```bash
make smoke-test
```

`make smoke-test`、`make smoke-test-full` 和 `make smoke-test-error`
现在都会直接读取生成出来的 payload 文件，而不是在 `Makefile` 中手写请求体。

对应的生成命令片段位于：

- `generated/docs/smoke-examples.md`

预期返回：

```json
{"data":{"greeting":{"message":"Hello, Codex"}}}
```

6. 继续执行扩展验证：

```bash
make smoke-test-full
make smoke-test-error
```

预期成功响应包括：

```json
{"data":{"greeting":{"message":"Hello, Codex"},"greetingUpper":{"message":"HELLO, CODEX"},"farewell":{"message":"Goodbye, Codex soon"}}}
{"data":{"echoGreeting":{"message":"Welcome, Codex"},"echoFarewell":{"message":"Goodbye, Codex soon"}}}
```

错误场景是 Connect server 故意实现出来的，用来验证错误是否能通过桥接层
回到 Router，并最终表现成标准 GraphQL error。

## 生成物目录

所有 `make gen` 的产物都会统一生成到一个目录下：

```text
generated/
├── app/
│   └── pluginbridge/
│       └── plugin_gen.go
├── router/
│   └── router.execution.config.json
└── services/
    ├── greeting/
    │   ├── buf.gen.yaml
    │   ├── buf.yaml
    │   └── greeting/v1/
    └── parting/
        ├── buf.gen.yaml
        ├── buf.yaml
        └── parting/v1/
```

这意味着你可以直接删掉整个 `generated/`，然后重新执行：

```bash
make gen
```

构建所需的生成物都在这个目录里，不再依赖目录外的零散生成文件。

这里刻意保留了一层 service 级别根目录，用来确保生成出来的 protobuf `source`
路径唯一：

- `greeting/v1/service.proto`
- `parting/v1/service.proto`

如果多个 service 都生成在相同的相对路径 `v1/service.proto` 下，
运行时会在 protobuf 全局注册表里发生冲突。

## 多 Service 单 Plugin 说明

这个仓库演示的是一套 **多 service、单 plugin 工程** 方案：

- 一个 plugin binary
- 一个共享 bridge runtime
- 多个生成出来的 gRPC service registration
- 多个 ConnectRPC upstream client

当前实现里，每个 service 的 bridge 都会生成到 plugin 输出目录里，
再由同一个 plugin 入口统一注册。

这里还有一个当前 Cosmo Router 实现层面的关键细节：

- Router 的选择粒度仍然是 execution config 里的 subgraph datasource
- 多个 subgraph 可以指向同一个 plugin binary name
- 但 Router 运行时仍然可能按 subgraph 各自拉起 plugin provider

所以这个 PoC 证明的是：
一个 plugin 工程可以服务多个 service contract；
但这不等于当前 Router 内部一定只会起一个 plugin 进程。

## 注意事项

- 这个 MVP 目前只支持 unary RPC
- 这个 MVP 故意使用了很小的 toy schema，避免无关复杂度
- plugin 是协议桥接层，Cosmo Router 本身仍然认为自己在调用 gRPC upstream
