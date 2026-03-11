[English](./README.md) | [中文](./README.zh-CN.md)

# Cosmo Connect Bridge PoC

This repository is a minimal proof of concept for the following request path:

`GraphQL request -> Cosmo Router -> gRPC plugin -> ConnectRPC server`

It validates a practical integration model for teams that already use
ConnectRPC and protobuf while Cosmo Router upstream subgraphs remain gRPC-only
in the current official implementation.

## Background

Cosmo Router already supports gRPC-backed subgraphs, but its upstream execution
path is still built around gRPC client semantics.

Many backend teams already standardize on:

- protobuf as the source of truth for contracts
- ConnectRPC as the server implementation stack
- no dedicated GraphQL server per backend service

That creates a real engineering gap:

- Router federation works well with GraphQL and gRPC upstreams
- existing backend services may already be ConnectRPC-first
- rewriting every backend as a GraphQL server is expensive
- modifying Router core just to validate this path is too heavy for a PoC

## Goals

This PoC is meant to validate the following:

- Cosmo Router can route GraphQL operations into plugin-backed gRPC datasources
- a single plugin project can register multiple generated gRPC service contracts
- the plugin can translate Router-side gRPC-style calls into ConnectRPC unary requests
- header forwarding and error mapping can live in a shared bridge runtime
- all generated artifacts can be recreated under one directory after deletion

## Implementation Strategy

This implementation intentionally does not modify Cosmo Router core. Instead it
uses the existing plugin boundary as the protocol bridge.

The solution has five layers:

1. GraphQL schema and WGC generation
2. Router execution config that maps subgraphs to plugin-backed gRPC datasources
3. A single plugin binary that registers multiple generated gRPC services
4. Generated plugin bridge code driven by a plugin configuration file
5. ConnectRPC upstream services that remain independently implemented

From Router's perspective it is still calling a gRPC upstream. From the backend
service perspective it is receiving a ConnectRPC request.

## Architecture Topology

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

## Call Sequence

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

## What This PoC Proves

- Cosmo Router can route a GraphQL operation into a gRPC-style plugin
- one plugin can implement generated gRPC service contracts for multiple services
- the plugin can forward calls to a ConnectRPC upstream service
- the plugin can apply a safe header allowlist
- the plugin can map ConnectRPC errors back into gRPC status errors for Router
- the caller still receives a normal GraphQL JSON response

## Repository Layout

- `graphql/schema/greeting.graphql`
  GraphQL source contract
- `generated`
  All generated proto, mapping, buf, and router execution artifacts
- `config/connect-bridge-plugin/services.json`
  Plugin generation config; it defines bridged services and smoke examples
- `router/config`
  Cosmo Router compose and local runtime config
- `cmd/connect-server`
  Minimal ConnectRPC upstream server implemented independently
- `cmd/connect-bridge-plugin`
  Cosmo Router plugin that bridges gRPC calls to ConnectRPC
- `docs`
  Background, architecture, and MVP scope documents

## Bridge Behavior

The plugin currently implements multiple generated gRPC services in a single
project:

- `greeting.v1.GreetingService`
- `parting.v1.PartingService`

The backed GraphQL operations currently include:

- `Query.greeting`
- `Query.greetingUpper`
- `Mutation.echoGreeting`
- `Query.farewell`
- `Mutation.echoFarewell`

The bridge applies a header allowlist before forwarding metadata to the Connect
upstream.

Default forwarded headers:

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

You can extend the allowlist with:

```bash
export CONNECT_HEADER_ALLOWLIST='x-tenant-id,x-debug-token'
```

Connect errors are converted into gRPC status codes inside the plugin before
the response returns to Router. This keeps the bridge aligned with Router's
current gRPC datasource contract.

## Plugin Generation Configuration

The automation boundary in this repository is the plugin, not the upstream
Connect server.

The plugin is generated from:

- `config/connect-bridge-plugin/services.json`

Current example:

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

Notes:

- `protobuf_dir` points to the generated protobuf directory
- the generator reads `service.proto` from that directory
- it extracts `service` and `go_package`
- it extracts RPC methods
- it writes smoke payloads under `generated/examples`
- it writes a markdown snippet under `generated/docs/smoke-examples.md`
- then it generates the plugin bridge code

Generated plugin code:

- `generated/app/pluginbridge/plugin_gen.go`

Generated smoke payloads:

- `generated/examples/basic_query.json`
- `generated/examples/full_query.json`
- `generated/examples/full_mutation.json`
- `generated/examples/error_query.json`

At runtime, `cmd/connect-bridge-plugin/main.go` only:

- builds the shared HTTP client and header forwarder
- loads the generated bridge registrations
- serves the generated gRPC-compatible plugin implementation

This keeps plugin wiring out of handwritten code, makes adding a new service
mostly a config-and-generation change, and remains fully rebuildable after
deleting `generated/`.

The Connect server is intentionally left independent. Backend teams can still
implement and run their own services without being coupled to this generator.

## Quick Start

Use a consistent Go toolchain before running commands:

```bash
source ~/.gvm/scripts/gvm
gvm use go1.24.1
```

1. Generate code and router config:

```bash
make gen
```

2. Build binaries:

```bash
make build
```

3. Start the Connect server:

```bash
make run-connect-server
```

4. In another terminal, start Cosmo Router:

```bash
make run-router
```

5. In another terminal, send a GraphQL request:

```bash
make smoke-test
```

`make smoke-test`, `make smoke-test-full`, and `make smoke-test-error` all read
their request bodies from generated payload files instead of hardcoded Makefile
strings.

For the generated command snippets, see:

- `generated/docs/smoke-examples.md`

Expected response:

```json
{"data":{"greeting":{"message":"Hello, Codex"}}}
```

6. Run the extended cases:

```bash
make smoke-test-full
make smoke-test-error
```

Expected successful responses include:

```json
{"data":{"greeting":{"message":"Hello, Codex"},"greetingUpper":{"message":"HELLO, CODEX"},"farewell":{"message":"Goodbye, Codex soon"}}}
{"data":{"echoGreeting":{"message":"Welcome, Codex"},"echoFarewell":{"message":"Goodbye, Codex soon"}}}
```

The error case is intentionally implemented in the Connect server to validate
that errors travel through the bridge and come back as standard GraphQL errors.

## Generated Layout

All `make gen` outputs are recreated under a single directory:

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

This means you can safely delete `generated/` and rerun:

```bash
make gen
```

No generated artifact outside `generated/` is required for the build.

The nested service roots are intentional. They keep generated protobuf source
paths unique:

- `greeting/v1/service.proto`
- `parting/v1/service.proto`

Without this, multiple services generated under the same relative
`v1/service.proto` path would conflict in the protobuf global registry.

## Multi-Service Single Plugin Note

This repository demonstrates a **multi-service, single plugin project**:

- one plugin binary
- one shared bridge runtime
- multiple generated gRPC service registrations
- multiple ConnectRPC upstream clients

Each service bridge is generated into the plugin output, and all of them are
registered from the same plugin entrypoint.

One important current Cosmo Router implementation detail:

- Router selection is still per subgraph datasource in execution config
- multiple subgraphs can point to the same plugin binary name
- Router may still instantiate plugin providers per subgraph

So this PoC proves that one plugin project can serve multiple service
contracts, but it does not guarantee that Router will only spawn one plugin
process at runtime.

## Notes

- this MVP currently supports unary RPC only
- this MVP intentionally uses a toy schema to keep unrelated complexity low
- the plugin is the protocol bridge; Cosmo Router still believes it is calling a gRPC upstream
