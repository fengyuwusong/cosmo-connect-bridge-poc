package bridge

import (
	"context"
	"net/http"
	"strings"

	"connectrpc.com/connect"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

var defaultAllowedHeaders = []string{
	"authorization",
	"traceparent",
	"tracestate",
	"baggage",
	"x-request-id",
	"x-correlation-id",
	"x-b3-traceid",
	"x-b3-spanid",
	"x-b3-parentspanid",
	"x-b3-sampled",
	"x-b3-flags",
}

type HeaderForwarder struct {
	allowed map[string]struct{}
}

func NewHeaderForwarder(allowlist string) *HeaderForwarder {
	allowed := make(map[string]struct{}, len(defaultAllowedHeaders))
	for _, key := range defaultAllowedHeaders {
		allowed[key] = struct{}{}
	}

	for _, key := range strings.Split(allowlist, ",") {
		normalized := strings.TrimSpace(strings.ToLower(key))
		if normalized == "" {
			continue
		}
		allowed[normalized] = struct{}{}
	}

	return &HeaderForwarder{allowed: allowed}
}

func (h *HeaderForwarder) CopyToHeader(ctx context.Context, target http.Header) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return
	}

	for key, values := range md {
		if len(key) > 0 && key[0] == ':' {
			continue
		}
		if _, ok := h.allowed[strings.ToLower(key)]; !ok {
			continue
		}
		for _, value := range values {
			target.Add(key, value)
		}
	}
}

type UnaryCaller[Req any, Resp any] func(context.Context, *connect.Request[Req]) (*connect.Response[Resp], error)

func ForwardUnary[Req any, Resp any](
	ctx context.Context,
	req *Req,
	forwarder *HeaderForwarder,
	call UnaryCaller[Req, Resp],
) (*Resp, error) {
	connectRequest := connect.NewRequest(req)
	forwarder.CopyToHeader(ctx, connectRequest.Header())
	resp, err := call(ctx, connectRequest)
	if err != nil {
		return nil, MapConnectError(err)
	}

	return resp.Msg, nil
}

func MapConnectError(err error) error {
	if err == nil {
		return nil
	}

	return status.Error(connectCodeToGRPCCode(connect.CodeOf(err)), err.Error())
}

func connectCodeToGRPCCode(code connect.Code) codes.Code {
	switch code {
	case connect.CodeCanceled:
		return codes.Canceled
	case connect.CodeUnknown:
		return codes.Unknown
	case connect.CodeInvalidArgument:
		return codes.InvalidArgument
	case connect.CodeDeadlineExceeded:
		return codes.DeadlineExceeded
	case connect.CodeNotFound:
		return codes.NotFound
	case connect.CodeAlreadyExists:
		return codes.AlreadyExists
	case connect.CodePermissionDenied:
		return codes.PermissionDenied
	case connect.CodeResourceExhausted:
		return codes.ResourceExhausted
	case connect.CodeFailedPrecondition:
		return codes.FailedPrecondition
	case connect.CodeAborted:
		return codes.Aborted
	case connect.CodeOutOfRange:
		return codes.OutOfRange
	case connect.CodeUnimplemented:
		return codes.Unimplemented
	case connect.CodeInternal:
		return codes.Internal
	case connect.CodeUnavailable:
		return codes.Unavailable
	case connect.CodeDataLoss:
		return codes.DataLoss
	case connect.CodeUnauthenticated:
		return codes.Unauthenticated
	default:
		return codes.Unknown
	}
}
