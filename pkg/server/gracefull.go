package server

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
)

type GracefulServer struct {
	server *http.Server
}

func NewGracefulServer(s *http.Server) *GracefulServer {
	return &GracefulServer{server: s}
}

func (gs *GracefulServer) Start() error {
	// Channel untuk menangkap error dari ListenAndServe
	errChan := make(chan error, 1)

	go func() {
		log.Println("[HTTP] Server berjalan di", gs.server.Addr)
		if err := gs.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	// Channel untuk menangkap signal OS
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)

	select {
	case <-quit:
		log.Println("[HTTP] Menerima signal shutdown...")
		return gs.Shutdown()
	case err := <-errChan:
		return err
	}
}

func (gs *GracefulServer) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	log.Println("[HTTP] Menunggu ongoing request selesai...")

	if err := gs.server.Shutdown(ctx); err != nil {
		log.Println("[HTTP] Shutdown gagal:", err)
		return err
	}

	log.Println("[HTTP] Shutdown sukses")
	return nil
}
