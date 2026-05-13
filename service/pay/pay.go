package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"mode-v2/service/pay/internal/config"
	"mode-v2/service/pay/internal/handler"
	"mode-v2/service/pay/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
)

func main() {
	var c config.Config
	conf.MustLoad("service/pay/etc/pay.yaml", &c)
	flag.Parse()

	if ds := os.Getenv("DB_DATASOURCE"); ds != "" {
		c.DB.DataSource = ds
	}

	svcCtx := svc.NewServiceContext(c)
	payHandler := handler.NewPayHandler(svcCtx)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/pay/", payHandler.ServeHTTP)

	addr := fmt.Sprintf("%s:%d", c.Host, c.Port)
	log.Printf("Pay service starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
