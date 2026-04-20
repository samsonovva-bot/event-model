package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"time"

	"myapp/internal/config"
	apphandlers "myapp/internal/handlers"
	"myapp/internal/users"
	webhandlers "myapp/internal/web/handlers"
	postgressql "myapp/pkg/client/postgressql" // замени путь, если postgres.go лежит в другом пакете
	"myapp/pkg/logger"

	"github.com/julienschmidt/httprouter"
)

func main() {
	loger := logger.GetLogger()
	loger.Info("create router")

	cfg := config.GetConfig()
	router := httprouter.New()

	ctx := context.Background()

	db, err := postgressql.NewClient(ctx, 5, cfg.Storge)
	if err != nil {
		loger.Fatal(err)
	}
	defer db.Close()

	userRepo := users.NewDB(db, loger)
	userService := users.NewService(userRepo, loger)

	registeredHandlers := []apphandlers.Handler{
		users.NewHandler(loger),
		webhandlers.NewHandler(userService, loger),
	}

	for _, handler := range registeredHandlers {
		handler.Register(router)
	}

	loger.Info("handlers registered")
	start(router, cfg)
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
