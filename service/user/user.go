package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"mode-v2/service/user/internal/config"
	"mode-v2/service/user/internal/handler"
	"mode-v2/service/user/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
)

func main() {
	var c config.Config
	conf.MustLoad("service/user/etc/user.yaml", &c)

	if ds := os.Getenv("DB_DATASOURCE"); ds != "" {
		c.DB.DataSource = ds
	}

	svcCtx := svc.NewServiceContext(c)
	userHandler := handler.NewUserHandler(svcCtx)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/user/", userHandler.ServeHTTP)
	mux.HandleFunc("/api/user/login", userHandler.ServeHTTP)
	mux.HandleFunc("/api/user/users", userHandler.ServeHTTP)

	addr := fmt.Sprintf("%s:%d", c.Host, c.Port)
	log.Printf("User service starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, corsMiddleware(mux)))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
