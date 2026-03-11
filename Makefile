MODULE=github.com/rqni/cosmo-connect-bridge-poc
ROUTER_PORT ?= 3003
CONNECT_SERVER_PORT ?= 8081
PLUGIN_NAME ?= connect-bridge
PLUGIN_VERSION ?= 0.1.0
GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)
PLUGIN_BIN_DIR=./plugins/$(PLUGIN_NAME)/bin
PLUGIN_BIN_PATH=$(PLUGIN_BIN_DIR)/$(GOOS)_$(GOARCH)
ROUTER_BIN_DIR=./router-bin
ROUTER_CONFIG=./router/config/router.local.yaml
GENERATED_DIR=./generated
ROUTER_EXECUTION_CONFIG=$(GENERATED_DIR)/router/router.execution.config.json
ROUTER_RUNTIME_CONFIG=$(GENERATED_DIR)/router/router.runtime.yaml
SMOKE_BASIC=$(GENERATED_DIR)/examples/basic_query.json
SMOKE_FULL_QUERY=$(GENERATED_DIR)/examples/full_query.json
SMOKE_FULL_MUTATION=$(GENERATED_DIR)/examples/full_mutation.json
SMOKE_ERROR=$(GENERATED_DIR)/examples/error_query.json

all: build

install-tools:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install connectrpc.com/connect/cmd/protoc-gen-connect-go@latest

gen: install-tools
	PLUGIN_NAME=$(PLUGIN_NAME) PLUGIN_VERSION=$(PLUGIN_VERSION) ./scripts/gen.sh

download-router:
	@mkdir -p $(ROUTER_BIN_DIR)
	@if [ ! -x $(ROUTER_BIN_DIR)/router ]; then \
		npx -y wgc@latest router download-binary -o $(ROUTER_BIN_DIR); \
	fi

build-connect-server:
	go build -o ./bin/connect-server ./cmd/connect-server

build-plugin:
	@mkdir -p $(PLUGIN_BIN_DIR)
	go build -o $(PLUGIN_BIN_PATH) ./cmd/connect-bridge-plugin
	chmod +x $(PLUGIN_BIN_PATH)

build: gen build-connect-server build-plugin

run-connect-server: gen build-connect-server
	CONNECT_SERVER_PORT=$(CONNECT_SERVER_PORT) ./bin/connect-server

run-router: gen build-plugin download-router
	@mkdir -p $(GENERATED_DIR)/router
	cp $(ROUTER_CONFIG) $(ROUTER_RUNTIME_CONFIG)
	perl -0pi -e 's#0.0.0.0:3003#0.0.0.0:$(ROUTER_PORT)#g' $(ROUTER_RUNTIME_CONFIG)
	$(ROUTER_BIN_DIR)/router -config $(ROUTER_RUNTIME_CONFIG)

smoke-test:
	curl -sS -X POST "http://127.0.0.1:$(ROUTER_PORT)/graphql" \
		-H 'content-type: application/json' \
		--data @$(SMOKE_BASIC)

smoke-test-full:
	curl -sS -X POST "http://127.0.0.1:$(ROUTER_PORT)/graphql" \
		-H 'content-type: application/json' \
		--data @$(SMOKE_FULL_QUERY)
	curl -sS -X POST "http://127.0.0.1:$(ROUTER_PORT)/graphql" \
		-H 'content-type: application/json' \
		--data @$(SMOKE_FULL_MUTATION)

smoke-test-error:
	curl -sS -X POST "http://127.0.0.1:$(ROUTER_PORT)/graphql" \
		-H 'content-type: application/json' \
		--data @$(SMOKE_ERROR)

clean:
	rm -rf ./bin ./plugins ./router-bin ./generated
