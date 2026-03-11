[English](./background.md) | [中文](./background.zh-CN.md)

# Background

## Problem

Cosmo Router currently supports gRPC-backed subgraphs, but the upstream call path
is implemented around gRPC client semantics.

Many backend teams use:

- protobuf as the source of truth
- ConnectRPC as the service implementation stack
- no dedicated GraphQL server per backend

This creates a mismatch between:

- Cosmo Router's current upstream execution model
- existing backend service protocol choices

## Goal

Validate whether a plugin can bridge Router gRPC-style upstream invocation into
a ConnectRPC upstream service without modifying Cosmo Router core.

## Why A Plugin

The Router already supports a plugin model for gRPC datasources. The plugin is
loaded as a local process and is expected to behave like a gRPC client endpoint
from the Router's perspective.

That makes it a good place to:

- accept the generated gRPC service contract
- translate the call into a ConnectRPC unary request
- return a protobuf response back to Router

## Generation Boundary

In this PoC, the automation boundary is the plugin project, not the upstream
Connect server.

The Connect server remains independently implemented by the backend side. The
generated part is the Router-facing bridge plugin, so Router deployment can be
standardized without forcing backend services into a generated server model.
