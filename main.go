package main

import (
	"context"
	"demo/gen/demo/echo"
	"log"
	"net"
	"net/http"
	"strings"

	"github.com/meshapi/grpc-api-gateway/gateway"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Service struct {
	echo.UnimplementedEchoServiceServer
}

func (Service) Echo(
	ctx context.Context,
	req *echo.EchoRequest) (*echo.EchoResponse, error) {

	response := &echo.EchoResponse{
		Text: req.Text,
	}

	if req.Capitalize {
		response.Text = strings.ToUpper(response.Text)
	}

	return response, nil
}

func main() {
	listener, err := net.Listen("tcp", ":40000")
	if err != nil {
		log.Fatalf("failed to listen: %s", err)
	}

	gateway := gateway.NewServeMux()
	connection, err := grpc.NewClient(
		":40000",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("could not dial gRPC server: %v", err)
	}

	server := grpc.NewServer()
	echo.RegisterEchoServiceServer(server, Service{})

	echo.RegisterEchoServiceHandler(context.Background(), gateway, connection)

	go func() {
		log.Fatalln(http.ListenAndServe("0.0.0.0:4000", gateway))
	}()

	if err := server.Serve(listener); err != nil {
		log.Fatalf("gRPC server failed: %v", err)
	}
}
