package main

import (
	"ApiGateway/internal/gateway"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/valyala/fasthttp"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatalf("Usage: go run main.go <gateway config path>")
	}

	gateway_loc := os.Args[1]

	log.Println("Starting ApiGateway")
	gtwy, err := gateway.LoadGateway(gateway_loc)
	if err != nil {
		panic(err)
	}
	if gtwy == nil {
		panic("Gateway load failure!")
	}

	listener, err := net.Listen("tcp", gtwy.ListenLocation)
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	server := fasthttp.Server{
		Handler:           gtwy.Entry,
		StreamRequestBody: true,
	}

	if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
		log.Printf("Server runtime err %v\n", err)
	}
}
