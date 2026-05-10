package main

import (
	"log"
	"net/http"

	"firecracker-demo/internal/api"
	"firecracker-demo/internal/network"
	"firecracker-demo/internal/repository"
	"firecracker-demo/internal/runtime/firecracker"
	"firecracker-demo/internal/service"
	"firecracker-demo/internal/storage"
	"firecracker-demo/pkg/config"
	"firecracker-demo/pkg/logger"
)

func main() {
	cfg := config.Load()
	logg := logger.New()

	repo := repository.NewInMemoryVMRepository()
	runtime := firecracker.NewClient(logg, cfg.FirecrackerBinaryPath, cfg.FirecrackerWorkspace)
	netManager := network.NewTapManager(logg, cfg.BridgeName, cfg.GuestSubnetPrefix)
	storageManager := storage.NewLocalManager(logg)

	vmService := service.NewVMService(repo, runtime, netManager, storageManager)
	handler := api.NewHandler(logg, vmService)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	logg.Info("api server is starting", "addr", cfg.HTTPPort)
	if err := http.ListenAndServe(cfg.HTTPPort, mux); err != nil {
		log.Fatal(err)
	}
}
