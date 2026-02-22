package interceptors

import (
	"context"
	"strings"

	"github.com/IvanOplesnin/GRPCGOLANG.git/internal/grpcserver"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type TokenVerifier interface {
	Verify(token string) (int32, error)
}

func AuthUnaryInterceptor(verifier TokenVerifier, publicMethods map[string]bool) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {

		if publicMethods[info.FullMethod] {
			return handler(ctx, req)
		}

		token, ok := extractBearer(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing token")
		}

		userID, err := verifier.Verify(token)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}

		ctx = grpcserver.WithUserID(ctx, userID)
		return handler(ctx, req)
	}
}

func extractBearer(ctx context.Context) (string, bool) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", false
	}
	vals := md.Get("authorization")
	if len(vals) == 0 {
		return "", false
	}

	v := strings.TrimSpace(vals[0])
	const prefix = "Bearer "
	if strings.HasPrefix(v, prefix) {
		return strings.TrimSpace(strings.TrimPrefix(v, prefix)), true
	}
	return v, true
}

type wrappedStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedStream) Context() context.Context { return w.ctx }

func AuthStreamInterceptor(verifier TokenVerifier, publicMethods map[string]bool) grpc.StreamServerInterceptor {
	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {

		if publicMethods[info.FullMethod] {
			return handler(srv, ss)
		}

		token, ok := extractBearer(ss.Context())
		if !ok {
			return status.Error(codes.Unauthenticated, "missing token")
		}

		userID, err := verifier.Verify(token)
		if err != nil {
			return status.Error(codes.Unauthenticated, "invalid token")
		}

		w := &wrappedStream{ServerStream: ss, ctx: grpcserver.WithUserID(ss.Context(), userID)}
		return handler(srv, w)
	}
}
