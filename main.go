package main

import (
	"context"
	"log"
	stdhttp "net/http" // alias standard library http
	"os"
	"os/signal"
	"syscall"
	"time"

	httph "github.com/arnoldkelly299/ecommerce-backend/internal/http"
	"github.com/arnoldkelly299/ecommerce-backend/internal/service"
	"github.com/arnoldkelly299/ecommerce-backend/internal/store"
)

func main() {
	//  Initiae store from the function stored in the memory.go file
	memStore := store.NewMemoryStore()

	//  Initializeing the  service
	orderSvc := service.NewOrderService(memStore)

	// startinmg  up the  HTTP handler
	handler := httph.NewHTTPHandler(orderSvc)

	// Setup mux for directing which requests goes to where and their routes
	mux := stdhttp.NewServeMux()
	httph.RegisterRoutes(mux, handler, memStore)

	// server up and running
	server := &stdhttp.Server{
		Addr:    ":8082",
		Handler: mux,
	}

	// Graceful shutdown lol
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Println("server started on :8082")
		if err := server.ListenAndServe(); err != nil && err != stdhttp.ErrServerClosed {
			log.Fatalf("server listen error: %v", err)
		}
	}()

	<-stop
	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("server shutdown error: %v", err)
	}

	log.Println("server stopped cleanly")
}
