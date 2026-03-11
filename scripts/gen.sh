#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MODULE="github.com/rqni/cosmo-connect-bridge-poc"
PLUGIN_NAME="${PLUGIN_NAME:-connect-bridge}"
PLUGIN_VERSION="${PLUGIN_VERSION:-0.1.0}"
GENERATED_DIR="${ROOT_DIR}/generated"
SERVICE_OUTPUT_DIR="${GENERATED_DIR}/services"
GOBIN_DIR="$(go env GOPATH)/bin"

echo "[gen] root directory: ${ROOT_DIR}"
echo "[gen] generated directory: ${GENERATED_DIR}"
echo "[gen] plugin name/version: ${PLUGIN_NAME}@${PLUGIN_VERSION}"
echo "[gen] this script regenerates all generated artifacts under generated/:"
echo "      - generated/services/*: proto, mapping, lock, buf config, Go protobuf/connect code"
echo "      - generated/router/*: router execution config"
echo "      - generated/app/pluginbridge/*: generated plugin bridge code"
echo "      - generated/examples/*: smoke-test GraphQL payloads"
echo "      - generated/docs/*: generated markdown snippets for README/verification"

rm -rf "${GENERATED_DIR}"
mkdir -p \
  "${GENERATED_DIR}/app/pluginbridge" \
  "${GENERATED_DIR}/docs" \
  "${GENERATED_DIR}/examples" \
  "${SERVICE_OUTPUT_DIR}/greeting/greeting/v1" \
  "${SERVICE_OUTPUT_DIR}/parting/parting/v1" \
  "${GENERATED_DIR}/router"

echo "[gen] writing buf config for greeting and parting services"
cat > "${SERVICE_OUTPUT_DIR}/greeting/buf.yaml" <<'EOF'
version: v2
modules:
  - path: .
EOF

cat > "${SERVICE_OUTPUT_DIR}/parting/buf.yaml" <<'EOF'
version: v2
modules:
  - path: .
EOF

cat > "${SERVICE_OUTPUT_DIR}/greeting/buf.gen.yaml" <<'EOF'
version: v2
plugins:
  - local: protoc-gen-go
    out: .
    opt:
      - paths=source_relative
  - local: protoc-gen-go-grpc
    out: .
    opt:
      - paths=source_relative
      - require_unimplemented_servers=false
  - local: protoc-gen-connect-go
    out: .
    opt:
      - paths=source_relative
EOF

cp "${SERVICE_OUTPUT_DIR}/greeting/buf.gen.yaml" "${SERVICE_OUTPUT_DIR}/parting/buf.gen.yaml"

echo "[gen] generating GraphQL -> protobuf contract for greeting"
wgc grpc-service generate \
  -i "${ROOT_DIR}/graphql/schema/greeting.graphql" \
  -o "${SERVICE_OUTPUT_DIR}/greeting/greeting/v1" \
  -p greeting.v1 \
  -g "${MODULE}/generated/services/greeting/greeting/v1" \
  GreetingService

echo "[gen] generating GraphQL -> protobuf contract for parting"
wgc grpc-service generate \
  -i "${ROOT_DIR}/graphql/schema/parting.graphql" \
  -o "${SERVICE_OUTPUT_DIR}/parting/parting/v1" \
  -p parting.v1 \
  -g "${MODULE}/generated/services/parting/parting/v1" \
  PartingService

echo "[gen] running buf generate for greeting Go/Connect stubs"
(
  cd "${SERVICE_OUTPUT_DIR}/greeting"
  PATH="${GOBIN_DIR}:$PATH" buf generate
)

echo "[gen] running buf generate for parting Go/Connect stubs"
(
  cd "${SERVICE_OUTPUT_DIR}/parting"
  PATH="${GOBIN_DIR}:$PATH" buf generate
)

echo "[gen] composing router execution config"
wgc router compose \
  -i "${ROOT_DIR}/router/config/router.compose.yaml" \
  -o "${GENERATED_DIR}/router/router.execution.config.json"

echo "[gen] injecting plugin definition into router execution config"
jq \
  '(.engineConfig.datasourceConfigurations[] | select(.customGraphql.grpc != null) | .customGraphql.grpc.plugin) = {"name":env.PLUGIN_NAME,"version":env.PLUGIN_VERSION}' \
  "${GENERATED_DIR}/router/router.execution.config.json" > "${GENERATED_DIR}/router/router.execution.config.tmp.json"

mv "${GENERATED_DIR}/router/router.execution.config.tmp.json" "${GENERATED_DIR}/router/router.execution.config.json"

echo "[gen] generating plugin bridge code, smoke payloads, and markdown snippets"
go run ./cmd/gen-plugin \
  -config "${ROOT_DIR}/config/connect-bridge-plugin/services.json" \
  -out "${GENERATED_DIR}/app/pluginbridge/plugin_gen.go" \
  -examples-dir "${GENERATED_DIR}/examples" \
  -snippets-out "${GENERATED_DIR}/docs/smoke-examples.md"

echo "[gen] generation complete"
echo "      plugin bridge: ${GENERATED_DIR}/app/pluginbridge/plugin_gen.go"
echo "      smoke examples: ${GENERATED_DIR}/examples/*.json"
echo "      smoke snippets: ${GENERATED_DIR}/docs/smoke-examples.md"
echo "      router config: ${GENERATED_DIR}/router/router.execution.config.json"
