package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"mode-v2/service/notify/internal/config"
	"mode-v2/service/notify/internal/handler"
	"mode-v2/service/notify/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
)

func main() {
	var c config.Config
	conf.MustLoad("service/notify/etc/notify.yaml", &c)
	flag.Parse()

	if ds := os.Getenv("DB_DATASOURCE"); ds != "" {
		c.DB.DataSource = ds
	}

	svcCtx := svc.NewServiceContext(c)
	notifyHandler := handler.NewNotifyHandler(svcCtx)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/notify/", notifyHandler.ServeHTTP)

	addr := fmt.Sprintf("%s:%d", c.Host, c.Port)
	log.Printf("Notify service starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
