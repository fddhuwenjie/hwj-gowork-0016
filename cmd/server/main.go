package main

import (
	"log"
	"net/http"
	"os"

	"dyebatch-review/internal/httpapi"
	"dyebatch-review/internal/repository"
	"dyebatch-review/internal/service"
)

func main() {
	repo := repository.NewMemoryRepository()
	svc := service.NewBatchService(repo)
	handler := httpapi.NewHandler(svc)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("dyebatch-review 服务启动，监听端口 %s", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal(err)
	}
}
