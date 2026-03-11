[English](./background.md) | [中文](./background.zh-CN.md)

# 背景

## 问题

Cosmo Router 当前已经支持 gRPC-backed subgraph，但它的上游调用路径本质上仍然
围绕 gRPC client 语义实现。

很多后端团队已经采用：

- protobuf 作为 source of truth
- ConnectRPC 作为服务端实现技术栈
- 不为每个后端单独维护 GraphQL server

这会导致以下落差：

- Cosmo Router 当前的 upstream 执行模型
- 现有后端服务的协议和技术栈选择

## 目标

验证是否可以在不修改 Cosmo Router 核心的前提下，通过 plugin 把 Router 的
gRPC-style upstream invocation 桥接到 ConnectRPC upstream service。

## 为什么选择 Plugin

Router 已经支持 gRPC datasource 的 plugin 模式。plugin 会以本地进程方式被加载，
并且从 Router 的视角看，它需要表现得像一个 gRPC client endpoint。

这正适合作为一层桥接：

- 接住生成出来的 gRPC service contract
- 把调用翻译成 ConnectRPC unary request
- 再把 protobuf response 返回给 Router

## 生成边界

这个 PoC 的自动化边界在 plugin 工程，而不在业务方的 Connect server。

Connect server 仍然保持独立实现，由业务方自行开发和启动；自动生成的部分是
面向 Router 的 bridge plugin。这样可以统一 Router 部署链路，而不会反过来要求
业务方服务也必须进入生成体系。
