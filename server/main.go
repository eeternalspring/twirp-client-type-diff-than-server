package main

import (
	// std
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	// local
	"example/gen/go/proto/api"
)

type TwirpService struct{}

var _ api.API = (*TwirpService)(nil)

func (*TwirpService) PostData(ctx context.Context, req *api.PostDataRequest) (*api.PostDataResponse, error) {
	for _, d := range req.GetData() {
		fmt.Printf("got data: %s\n", d.GetContent())
	}

	return &api.PostDataResponse{Message: "Data received"}, nil
}

func start(ctx context.Context, httpServer *http.Server, ready chan<- int) (err error) {
	var cnclContext context.Context
	var cnclFn context.CancelFunc
	cnclContext, cnclFn = context.WithCancel(ctx)
	go func() {
		var listener net.Listener
		var err error
		listener, err = net.Listen("tcp", httpServer.Addr)
		if err != nil {
			ready <- 0
			cnclFn()
			return
		}

		ready <- listener.Addr().(*net.TCPAddr).Port
		err = httpServer.Serve(listener)
		if err != nil {
			panic("failed to serve: %s\n" + err.Error())
		}
	}()

	<-ctx.Done()
	return httpServer.Shutdown(cnclContext)
}

func main() {
	var mux = http.NewServeMux()
	var twirpHandler = api.NewAPIServer(&TwirpService{}, nil)

	mux.Handle(twirpHandler.PathPrefix(), twirpHandler)

	var httpServer = &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	var ctx context.Context
	ctx, _ = signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)

	var err error

	if err = start(ctx, httpServer, make(chan int, 10)); err != nil {
		fmt.Printf("server error: %s\n", err.Error())
	}
}
