package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	pluginbridgegen "github.com/rqni/cosmo-connect-bridge-poc/generated/app/pluginbridge"
	"github.com/rqni/cosmo-connect-bridge-poc/internal/bridge"
	"github.com/rqni/cosmo-connect-bridge-poc/internal/env"
	routerplugin "github.com/wundergraph/cosmo/router-plugin"
	"google.golang.org/grpc"
)

func main() {
	port, err := env.Int("CONNECT_SERVER_PORT", 8081)
	if err != nil {
		log.Fatal(err)
	}

	upstreamURL := env.String("CONNECT_SERVER_URL", fmt.Sprintf("http://127.0.0.1:%d", port))
	allowlist := env.String("CONNECT_HEADER_ALLOWLIST", "")
	httpClient := &http.Client{Timeout: 5 * time.Second}
	headerForwarder := bridge.NewHeaderForwarder(allowlist)

	plugin, err := routerplugin.NewRouterPlugin(func(server *grpc.Server) {
		pluginbridgegen.RegisterGeneratedServices(server, httpClient, upstreamURL, headerForwarder)
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("connect bridge plugin serving, upstream=%s", upstreamURL)
	plugin.Serve()
}
