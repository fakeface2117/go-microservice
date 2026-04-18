package httpapi

import "context"

type contextKey int

const requestIdKey contextKey = iota

func WithRequestIdContext(ctx context.Context, requestId string) context.Context {
	return context.WithValue(ctx, requestIdKey, requestId)
}

func RequestIdFromContext(ctx context.Context) string {
	val := ctx.Value(requestIdKey).(string)
	return val
}
