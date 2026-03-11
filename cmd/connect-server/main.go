package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"

	"connectrpc.com/connect"
	greetingv1 "github.com/rqni/cosmo-connect-bridge-poc/generated/services/greeting/greeting/v1"
	greetingconnect "github.com/rqni/cosmo-connect-bridge-poc/generated/services/greeting/greeting/v1/v1connect"
	partingv1 "github.com/rqni/cosmo-connect-bridge-poc/generated/services/parting/parting/v1"
	partingconnect "github.com/rqni/cosmo-connect-bridge-poc/generated/services/parting/parting/v1/v1connect"
	"github.com/rqni/cosmo-connect-bridge-poc/internal/env"
)

type upstreamServer struct{}

func (s *upstreamServer) QueryGreeting(
	_ context.Context,
	req *connect.Request[greetingv1.QueryGreetingRequest],
) (*connect.Response[greetingv1.QueryGreetingResponse], error) {
	message, err := buildGreetingMessage("Hello", req.Msg.GetName())
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&greetingv1.QueryGreetingResponse{
		Greeting: &greetingv1.Greeting{
			Message: message,
		},
	}), nil
}

func (s *upstreamServer) QueryGreetingUpper(
	_ context.Context,
	req *connect.Request[greetingv1.QueryGreetingUpperRequest],
) (*connect.Response[greetingv1.QueryGreetingUpperResponse], error) {
	message, err := buildGreetingMessage("Hello", req.Msg.GetName())
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&greetingv1.QueryGreetingUpperResponse{
		GreetingUpper: &greetingv1.Greeting{
			Message: strings.ToUpper(message),
		},
	}), nil
}

func (s *upstreamServer) MutationEchoGreeting(
	_ context.Context,
	req *connect.Request[greetingv1.MutationEchoGreetingRequest],
) (*connect.Response[greetingv1.MutationEchoGreetingResponse], error) {
	message, err := buildGreetingMessage(req.Msg.GetInput().GetPrefix(), req.Msg.GetInput().GetName())
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&greetingv1.MutationEchoGreetingResponse{
		EchoGreeting: &greetingv1.Greeting{
			Message: message,
		},
	}), nil
}

func (s *upstreamServer) QueryFarewell(
	_ context.Context,
	req *connect.Request[partingv1.QueryFarewellRequest],
) (*connect.Response[partingv1.QueryFarewellResponse], error) {
	message, err := buildFarewellMessage("", req.Msg.GetName())
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&partingv1.QueryFarewellResponse{
		Farewell: &partingv1.Farewell{
			Message: message,
		},
	}), nil
}

func (s *upstreamServer) MutationEchoFarewell(
	_ context.Context,
	req *connect.Request[partingv1.MutationEchoFarewellRequest],
) (*connect.Response[partingv1.MutationEchoFarewellResponse], error) {
	message, err := buildFarewellMessage(req.Msg.GetInput().GetSuffix(), req.Msg.GetInput().GetName())
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&partingv1.MutationEchoFarewellResponse{
		EchoFarewell: &partingv1.Farewell{
			Message: message,
		},
	}), nil
}

func buildGreetingMessage(prefix string, name string) (string, error) {
	if name == "error" {
		return "", connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("name %q is reserved for error testing", name))
	}

	if prefix == "" {
		prefix = "Hello"
	}

	return fmt.Sprintf("%s, %s", prefix, name), nil
}

func buildFarewellMessage(suffix string, name string) (string, error) {
	if name == "error" {
		return "", connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("name %q is reserved for error testing", name))
	}

	if suffix == "" {
		suffix = "soon"
	}

	return fmt.Sprintf("Goodbye, %s %s", name, strings.TrimSpace(suffix)), nil
}

func main() {
	port, err := env.Int("CONNECT_SERVER_PORT", 8081)
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	upstream := &upstreamServer{}
	greetingPath, greetingHandler := greetingconnect.NewGreetingServiceHandler(upstream)
	mux.Handle(greetingPath, greetingHandler)
	partingPath, partingHandler := partingconnect.NewPartingServiceHandler(upstream)
	mux.Handle(partingPath, partingHandler)

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	log.Printf("connect server listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
