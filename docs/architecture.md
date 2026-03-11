[English](./architecture.md) | [中文](./architecture.zh-CN.md)

# Architecture

## Runtime Flow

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

## Request Path

1. Client sends GraphQL query to Cosmo Router.
2. Router matches the GraphQL field using the generated mapping.
3. Router selects the subgraph datasource from execution config.
4. Because the datasource contains a plugin definition, Router invokes the
   plugin instead of dialing a remote gRPC server directly.
5. The single plugin binary dispatches the RPC to the matching service adapter.
6. The adapter forwards the unary request through a Connect client.
7. Connect server returns the protobuf response payload.
8. Plugin returns the protobuf response to Router.
9. Router maps the response back into GraphQL JSON.

## Plugin Generation

The generated part is the plugin bridge:

- it reads `config/connect-bridge-plugin/services.json`
- each service points to a generated `protobuf_dir`
- the same config also defines smoke example payloads
- the generator parses `service.proto`
- it produces gRPC-compatible bridge code for the plugin automatically
- it emits reusable request payloads under `generated/examples`
- it emits a markdown snippet under `generated/docs/smoke-examples.md`

The Connect server remains independently implemented and is not generated.

## Generated Artifact Layout

All generated files live under `generated/` and can be recreated from scratch.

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

The extra service-level directory is required so each generated protobuf file
keeps a unique source path. This avoids protobuf runtime registration conflicts
when a single process loads more than one generated service.

## Important Constraint

This PoC does not make Router upstream transport natively support ConnectRPC.
It proves that a bridge can be implemented behind the existing plugin boundary.
