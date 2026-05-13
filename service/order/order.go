package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"mode-v2/service/order/internal/config"
	"mode-v2/service/order/internal/handler"
	_ "mode-v2/service/order/internal/platform"
	"mode-v2/service/order/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
)

func main() {
	var c config.Config
	conf.MustLoad("service/order/etc/order.yaml", &c)
	flag.Parse()

	if ds := os.Getenv("DB_DATASOURCE"); ds != "" {
		c.DB.DataSource = ds
	}

	svcCtx := svc.NewServiceContext(c)
	orderHandler := handler.NewOrderHandler(svcCtx)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/order/", orderHandler.ServeHTTP)

	addr := fmt.Sprintf("%s:%d", c.Host, c.Port)
	log.Printf("Order service starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
