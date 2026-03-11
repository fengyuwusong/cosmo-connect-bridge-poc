[English](./mvp-scope.md) | [中文](./mvp-scope.zh-CN.md)

# MVP Scope

## In Scope

- Multiple services under one plugin project
- Unary RPC only
- Generated proto + mapping via WGC
- ConnectRPC upstream server
- Cosmo Router local binary
- Plugin-based bridge
- Configuration-driven plugin generation
- Generated smoke payloads and command snippets

## Out Of Scope

- Streaming RPC
- Production hardening
- Retry and circuit breaking
- Multi-subgraph support
- Studio or control plane publishing
- Router core changes
- Generated upstream server implementation
