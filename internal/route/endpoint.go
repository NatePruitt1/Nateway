package route

import (
	"context"
	"errors"

	"github.com/valyala/fasthttp"
)

var ErrNoRoute error = errors.New("no route found")

type Endpoint struct {
	AuthRequired bool   `json:"auth_required"`
	AuthKey      string `json:"auth_key"`
	Address      string `json:"address"`
	Client       *fasthttp.HostClient
}

type ctxKey struct{}

func WithID(ctx *fasthttp.RequestCtx, endpoint *Endpoint) {
	ctx.SetUserValue(ctxKey{}, endpoint)
}

func FromContext(ctx context.Context) *Endpoint {
	ep, ok := ctx.Value(ctxKey{}).(*Endpoint)
	if !ok {
		return nil
	} else {
		return ep
	}
}
