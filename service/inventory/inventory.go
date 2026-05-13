package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"mode-v2/service/inventory/internal/config"
	"mode-v2/service/inventory/internal/handler"
	"mode-v2/service/inventory/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
)

func main() {
	var c config.Config
	conf.MustLoad("service/inventory/etc/inventory.yaml", &c)
	flag.Parse()

	if ds := os.Getenv("DB_DATASOURCE"); ds != "" {
		c.DB.DataSource = ds
	}

	svcCtx := svc.NewServiceContext(c)
	inventoryHandler := handler.NewInventoryHandler(svcCtx)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/inventory/", inventoryHandler.ServeHTTP)

	addr := fmt.Sprintf("%s:%d", c.Host, c.Port)
	log.Printf("Inventory service starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
