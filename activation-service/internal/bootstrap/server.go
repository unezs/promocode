package bootstrap

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	pb "promo-codes/activation-service/internal/pb/activation_api"

	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func AppRun(api pb.ActivationServiceServer) error {
	listener, err := net.Listen("tcp", ":50052")
	if err != nil {
		return err
	}
	server := grpc.NewServer()
	pb.RegisterActivationServiceServer(server, api)
	defer server.Stop()

	go func() {
		slog.Info("gRPC на порту 50052")
		if err := server.Serve(listener); err != nil {
			slog.Error("остановка gRPC", "error", err)
		}
	}()
	return runGatewayServer()
}

func runGatewayServer() error {
	const swaggerPath = "internal/pb/swagger/activation_api/activation.swagger.json"
	if _, err := os.Stat(swaggerPath); err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := pb.RegisterActivationServiceHandlerFromEndpoint(ctx, mux, "127.0.0.1:50052", opts); err != nil {
		return err
	}

	router := chi.NewRouter()
	router.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, swaggerPath)
	})
	router.Get("/docs/*", httpSwagger.Handler(httpSwagger.URL("/swagger.json")))
	router.Mount("/", mux)

	slog.Info("Swagger UI на http://127.0.0.1:8081/docs/index.html")
	server := http.Server{Addr: ":8081", Handler: router, ReadHeaderTimeout: 5 * time.Second}
	return server.ListenAndServe()
}
