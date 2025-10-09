package interceptors

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const AuthToken = "x-auth-token"

func ServerAuthUnary(validToken string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		if err := check(ctx, validToken); err != nil {
			return nil, err
		}
		return handler(ctx, req)
	}
}

func ServerAuthStream(validToken string) grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if err := check(ss.Context(), validToken); err != nil {
			return err
		}
		return handler(srv, ss)
	}
}

func check(ctx context.Context, valid string) error {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "no metadata")
	}
	token := md.Get(AuthToken)
	if len(token) == 0 || token[0] != valid {
		return status.Error(codes.Unauthenticated, "invalid token")
	}
	return nil
}

func ClientPerRPC(token string) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		ctx = metadata.AppendToOutgoingContext(ctx, AuthToken, token)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

func ClientPerRPCStream(token string) grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		ctx = metadata.AppendToOutgoingContext(ctx, AuthToken, token)
		return streamer(ctx, desc, cc, method, opts...)
	}
}

func Must[T any](v T, err error) T {
	if err != nil {
		panic(fmt.Sprintf("auth must: %v", err))
	}
	return v
}
