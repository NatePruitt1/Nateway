package route

import (
	"context"
	"errors"
)

var ErrNoRoute error = errors.New("no route found")

type Endpoint struct {
	AuthRequired bool   `json:"auth_required"`
	AuthKey      string `json:"auth_key"`
	Address      string `json:"address"`
}

type ctxKey struct{}

func WithID(ctx context.Context, endpoint *Endpoint) context.Context {
	return context.WithValue(ctx, ctxKey{}, endpoint)
}

func FromContext(ctx context.Context) *Endpoint {
	ep, ok := ctx.Value(ctxKey{}).(*Endpoint)
	if !ok {
		return nil
	} else {
		return ep
	}
}
