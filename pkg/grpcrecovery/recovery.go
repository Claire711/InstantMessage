package grpcrecovery

import (
	log "NeauIM/pkg/log"
	"context"
	"runtime/debug"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UnaryServerInterceptor 返回一个 gRPC 一元拦截器，捕获 handler 中的 panic 并转为 Internal 错误。
func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		defer func() {
			if r := recover(); r != nil {
				stack := string(debug.Stack())
				log.Sugar.Errorf("[gRPC Recovery] panic in %s: %v\n%s", info.FullMethod, r, stack)
				err = status.Errorf(codes.Internal, "internal panic: %v", r)
			}
		}()
		return handler(ctx, req)
	}
}
