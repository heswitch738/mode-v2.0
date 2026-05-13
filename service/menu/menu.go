package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"mode-v2/service/menu/internal/config"
	"mode-v2/service/menu/internal/handler"
	"mode-v2/service/menu/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
)

func main() {
	var c config.Config
	conf.MustLoad("service/menu/etc/menu.yaml", &c)
	flag.Parse()

	if ds := os.Getenv("DB_DATASOURCE"); ds != "" {
		c.DB.DataSource = ds
	}

	svcCtx := svc.NewServiceContext(c)
	menuHandler := handler.NewMenuHandler(svcCtx)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/menu/", menuHandler.ServeHTTP)
	mux.Handle("/uploads/menu/", http.StripPrefix("/uploads/menu/", http.FileServer(http.Dir("uploads/menu"))))

	addr := fmt.Sprintf("%s:%d", c.Host, c.Port)
	log.Printf("Menu service starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
