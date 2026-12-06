package ratelimit

import (
	"ApiGateway/internal/config"
	"ApiGateway/internal/middleware"
	"log"
	"net"
	"net/http"

	"github.com/redis/go-redis/v9"
	"github.com/valyala/fasthttp"
)

type Limiter struct {
	GlobalBucket TokenBucket
	PathBucket   TokenBucket
	HostBucket   TokenBucket
}

func LimiterFromConfig(cfg *config.Limiter, redisClient *redis.Client) *Limiter {
	return &Limiter{
		GlobalBucket: BucketFromConfig(cfg.GlobalBucket, redisClient),
		PathBucket:   BucketFromConfig(cfg.PathBucket, redisClient),
		HostBucket:   BucketFromConfig(cfg.HostBucket, redisClient),
	}
}

func Middleware(limiter *Limiter) middleware.Middleware {
	return func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return func(ctx *fasthttp.RequestCtx) {
			// Check the general token bucket.
			if limiter.GlobalBucket != nil {
				ok, _, err := limiter.GlobalBucket.AllowAll(ctx)

				if err != nil {
					log.Printf("Error encountered allowing request in general token bucket: %v", err)
					ctx.Error(http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
					return
				} else if !ok {
					log.Printf("General rate limit exceeded.")
					ctx.Error(http.StatusText(http.StatusTooManyRequests), http.StatusTooManyRequests)
					return
				}
			}

			if limiter.PathBucket != nil {
				ok, _, err := limiter.PathBucket.Allow(ctx, string(ctx.URI().Path()))
				if err != nil {
					log.Printf("Error encountered allowing request in path token bucket: %v", err)
					ctx.Error(http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
					return
				} else if !ok {
					log.Printf("Path rate limit exceeded on %s.", ctx.URI().Path())
					ctx.Error(http.StatusText(http.StatusTooManyRequests), http.StatusTooManyRequests)
					return
				}
			}

			if limiter.HostBucket != nil {
				host, _, err := net.SplitHostPort(ctx.RemoteAddr().String())

				if err != nil {
					log.Printf("Error encountered parsing request host %s: %v", ctx.RemoteAddr(), err)
					ctx.Error(http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
					return
				}

				ok, _, err := limiter.HostBucket.Allow(ctx, host)
				if err != nil {
					log.Printf("Error encountered allowing request in ip token bucket: %v", err)
					ctx.Error(http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
					return
				} else if !ok {
					log.Printf("IP specific rate limit exceeded for ip %s on path %s", ctx.RemoteAddr(), ctx.URI().Path())
					ctx.Error(http.StatusText(http.StatusTooManyRequests), http.StatusTooManyRequests)
					return
				}
			}

			next(ctx)
		}
	}
}
