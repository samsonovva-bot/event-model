package main

import (
	"fmt"
	"myapp/internal/config"
	"myapp/internal/users"
	"myapp/pkg/logger"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/julienschmidt/httprouter"
)

func main() {
	loger := logger.GetLogger()
	loger.Info("Create router")
	router := httprouter.New()

	cfg := config.GetConfig

	handler := users.NewHandler(loger)
	handler.Register(router)
	loger.Info("register user handler")
	start(router, cfg())
}

func start(router *httprouter.Router, cfg *config.Config) {
	loger := logger.GetLogger()
	loger.Info("start application")

	var listener net.Listener
	var listenErr error

	if cfg.Listen.Type == "sock" {
		appdir, err := filepath.Abs(filepath.Dir(os.Args[0]))
		if err != nil {
			loger.Fatal(err)
		}
		loger.Info("create socket")
		socketPath := path.Join(appdir, "app.sock")
		loger.Debugf("socket %s", socketPath)

		listener, listenErr = net.Listen("unix", socketPath)
		loger.Infof("server is listening %s", socketPath)
	} else {
		loger.Info("listen tcp")
		listener, listenErr = net.Listen("tcp", fmt.Sprintf("%s:%s", cfg.Listen.BindId, cfg.Listen.Port))
		loger.Infof("server is listening %s:%s", cfg.Listen.BindId, cfg.Listen.Port)
	}

	if listenErr != nil {
		loger.Fatal(listenErr)
	}

	server := &http.Server{
		Handler:      router,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	loger.Fatal(server.Serve(listener))
}
