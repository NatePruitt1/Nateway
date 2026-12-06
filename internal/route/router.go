package route

import (
	"ApiGateway/internal/middleware"
	"log"
	"net/http"
	"regexp"

	"github.com/valyala/fasthttp"
)

type Router interface {
	GetEndpoint(r *fasthttp.RequestCtx) (*Endpoint, error)
}

const pathValidationPattern = `^(/|(/(\.?[\p{L}\p{N}\p{M}])+)+)$`

func getPathValidationPattern() *regexp.Regexp {
	return regexp.MustCompile(pathValidationPattern)
}

func Middleware(routes Router) middleware.Middleware {
	return func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return func(ctx *fasthttp.RequestCtx) {
			endpoint, err := routes.GetEndpoint(ctx)
			if err != nil || endpoint == nil {
				log.Printf("No route found for %s", ctx.URI().Path())
				ctx.Error("Endpoint not found.", http.StatusNotFound)
				return
			}

			WithID(ctx, endpoint)

			next(ctx)
		}
	}
}
