package grpcserver

import "context"

type ctxKey int

const userIDKey ctxKey = iota

func WithUserID(ctx context.Context, userID int32) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

func UserIDFromCtx(ctx context.Context) (int32, bool) {
	v := ctx.Value(userIDKey)
	id, ok := v.(int32)
	return id, ok
}
