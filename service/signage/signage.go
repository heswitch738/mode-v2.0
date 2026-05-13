package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"mode-v2/service/signage/internal/config"
	"mode-v2/service/signage/internal/handler"
	"mode-v2/service/signage/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
)

func main() {
	var c config.Config
	conf.MustLoad("service/signage/etc/signage.yaml", &c)

	if ds := os.Getenv("DB_DATASOURCE"); ds != "" {
		c.DB.DataSource = ds
	}

	svcCtx := svc.NewServiceContext(c)
	signageHandler := handler.NewSignageHandler(svcCtx)

	mux := http.NewServeMux()

	// 公开接口（无需鉴权，供大屏端调用）
	mux.HandleFunc("/api/signage/display/", signageHandler.Display)

	// 图片上传
	mux.HandleFunc("/api/signage/upload", signageHandler.Upload)

	// 静态文件服务（上传的图片）
	uploadDir := "uploads/signage"
	os.MkdirAll(uploadDir, 0755)
	absDir, _ := filepath.Abs(uploadDir)
	mux.Handle("/uploads/signage/", http.StripPrefix("/uploads/signage/", http.FileServer(http.Dir(absDir))))

	// 管理接口（需要鉴权，由网关注入X-Shop-ID）
	mux.HandleFunc("/api/signage/signs/", signageHandler.ServeHTTP)
	mux.HandleFunc("/api/signage/signs", signageHandler.ServeHTTP)

	addr := fmt.Sprintf("%s:%d", c.Host, c.Port)
	log.Printf("Signage service starting on %s", addr)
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

