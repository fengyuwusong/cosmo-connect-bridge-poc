[English](./architecture.md) | [中文](./architecture.zh-CN.md)

# 架构

## 运行时拓扑

```mermaid
flowchart LR
  A["GraphQL Client"]
  B["Cosmo Router"]
  C["gRPC Plugin Interface"]
  D["Single Plugin Binary"]
  E["Service Adapters"]
  F["ConnectRPC Server"]

  A --> B
  B --> C
  C --> D
  D --> E
  E --> F
```

## 请求路径

1. 客户端把 GraphQL query 发到 Cosmo Router。
2. Router 根据生成出来的 mapping 定位对应字段。
3. Router 根据 execution config 选择 subgraph datasource。
4. 因为这个 datasource 带有 plugin 定义，Router 不会直连远端 gRPC server，
   而是转而调用 plugin。
5. 单个 plugin binary 再把 RPC 分发到匹配的 service adapter。
6. adapter 通过 Connect client 发起 unary 请求。
7. Connect server 返回 protobuf response payload。
8. plugin 把 protobuf response 再返回给 Router。
9. Router 把结果组装回 GraphQL JSON。

## Plugin 生成

自动生成的部分是 plugin bridge：

- 读取 `config/connect-bridge-plugin/services.json`
- 每个 service 通过 `protobuf_dir` 指向生成出来的 protobuf 目录
- 同一份配置还会定义 smoke 示例 payload
- 生成器解析 `service.proto`
- 自动生成面向 plugin 的 gRPC-compatible bridge 代码
- 生成可复用的请求 payload 到 `generated/examples`
- 生成 README 可引用的命令片段到 `generated/docs/smoke-examples.md`

Connect server 则保持独立实现，不参与自动生成。

## 生成物布局

所有生成文件都放在 `generated/` 下，并且可以从零重建。

```text
generated/
├── app/
│   └── pluginbridge/
├── docs/
├── examples/
├── router/
└── services/
    ├── greeting/
    │   └── greeting/v1/
    └── parting/
        └── parting/v1/
```

额外的 service 根目录是必须的，这样每个 protobuf 文件才能保持唯一的 source path。
否则一个进程同时加载多个生成 service 时，会在 protobuf runtime 注册表里冲突。

## 关键限制

这个 PoC 并没有让 Router 原生支持 ConnectRPC upstream transport。
它证明的是：可以在现有 plugin 边界之后实现一层桥接。
