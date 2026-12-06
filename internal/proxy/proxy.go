package proxy

import (
	"ApiGateway/internal/route"
	"io"
	"log"
	"net/http"

	"github.com/valyala/fasthttp"
)

func Log(w http.ResponseWriter, r *http.Request) {
	ep, ok := r.Context().Value("endpoint").(*route.Endpoint)
	if !ok {
		log.Printf("%s\t->%s\t->404", r.RemoteAddr, r.URL)
	} else {
		log.Printf("%s\t->%s\t->%s", r.RemoteAddr, r.URL, ep.Address)
	}
}

func ProxyHandler() fasthttp.RequestHandler {
	return fasthttp.RequestHandler(func(ctx *fasthttp.RequestCtx) {
		// Send the request to the endpoint.
		endpoint := route.FromContext(ctx)
		if endpoint == nil {
			log.Println("No route found for proxy.")
			ctx.Response.Header.SetStatusCode(404)
			return
		}

		req := fasthttp.AcquireRequest()
		resp := fasthttp.AcquireResponse()

		defer fasthttp.ReleaseRequest(req)

		ctx.Request.Header.CopyTo(&req.Header)
		req.SetRequestURIBytes(ctx.RequestURI())
		req.Header.SetHost(string(ctx.Host()))

		req.SetBodyStream(ctx.RequestBodyStream(), ctx.Request.Header.ContentLength())

		if err := endpoint.Client.Do(req, resp); err != nil {
			fasthttp.ReleaseResponse(resp)
			ctx.SetStatusCode(fasthttp.StatusBadGateway)
			ctx.SetBodyString("failed to get response from upstream host.")
			return
		}

		resp.Header.CopyTo(&ctx.Response.Header)
		ctx.SetStatusCode(resp.StatusCode())

		ctx.SetBodyStream(&pooledBodyStream{
			Reader: resp.BodyStream(),
			resp:   resp,
		}, resp.Header.ContentLength())
	})
}

type pooledBodyStream struct {
	io.Reader
	resp *fasthttp.Response
}

func (p *pooledBodyStream) Close() error {
	var err error
	if c, ok := p.Reader.(io.Closer); ok {
		err = c.Close()
	}
	fasthttp.ReleaseResponse(p.resp)
	return err
}
