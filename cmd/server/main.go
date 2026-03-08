package main

import (
	"log"
	"net/http"

	"qq-video-editor/internal/config"
	apphttp "qq-video-editor/internal/http"
	"qq-video-editor/internal/service"
	"qq-video-editor/internal/store"
)

func main() {
	cfg := config.Default()
	st := store.NewMemoryStore()

	bindSvc := service.NewBindingService(st)
	matSvc := service.NewMaterialService(cfg, st)
	taskSvc := service.NewTaskService(cfg, st)
	service.StartCleanupLoop(cfg, st)

	srv := apphttp.NewServer(bindSvc, matSvc, taskSvc)
	log.Printf("server listening on %s", cfg.HTTPAddr)
	if err := http.ListenAndServe(cfg.HTTPAddr, srv.Handler()); err != nil {
		log.Fatal(err)
	}
}
