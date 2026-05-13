package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"mode-v2/service/data/internal/config"
	"mode-v2/service/data/internal/handler"
	"mode-v2/service/data/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
)

func main() {
	var c config.Config
	conf.MustLoad("service/data/etc/data.yaml", &c)
	flag.Parse()

	if ds := os.Getenv("DB_DATASOURCE"); ds != "" {
		c.DB.DataSource = ds
	}

	svcCtx := svc.NewServiceContext(c)
	dataHandler := handler.NewDataHandler(svcCtx)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/data/", dataHandler.ServeHTTP)

	addr := fmt.Sprintf("%s:%d", c.Host, c.Port)
	log.Printf("Data service starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
