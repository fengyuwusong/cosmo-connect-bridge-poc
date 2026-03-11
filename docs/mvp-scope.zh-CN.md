[English](./mvp-scope.md) | [中文](./mvp-scope.zh-CN.md)

# MVP 范围

## 范围内

- 多个 service，共用一个 plugin 工程
- unary RPC only
- 通过 WGC 生成 proto 和 mapping
- ConnectRPC upstream server
- Cosmo Router 本地二进制
- plugin-based bridge
- plugin 配置驱动生成
- 生成 smoke payload 和命令片段

## 范围外

- streaming RPC
- 生产级加固
- retry 和 circuit breaking
- Studio 或 control plane publish
- Router 核心改动
- 完全无手写业务逻辑的 upstream 行为生成
