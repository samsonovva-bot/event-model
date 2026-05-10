package main

import (
	"context"
	"fmt"
	authotp "myapp/internal/auth_otp"
	authsession "myapp/internal/auth_session"
	"myapp/internal/config"
	equipment "myapp/internal/events/equipment"
	event "myapp/internal/events/event"
	menu "myapp/internal/events/menu"
	venue "myapp/internal/events/venue"
	apphandlers "myapp/internal/handlers"
	"myapp/internal/users"
	webhandlers "myapp/internal/web/handlers"
	postgressql "myapp/pkg/client/postgressql"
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

	otpRepo := authotp.NewDB(db, loger)
	otpService := authotp.NewService(otpRepo, loger)

	sessionRepo := authsession.NewDB(db, loger)
	sessionService := authsession.NewService(sessionRepo, loger)

	menuRepo := menu.NewStore(db)
	menuService := menu.NewService(
		menuRepo,
		menuRepo,
		menuRepo,
		menuRepo,
		loger,
	)

	venueRepo := venue.NewStore(db)
	venueService := venue.NewService(
		venueRepo,
		venueRepo,
		venueRepo,
		loger,
	)

	equipmentRepo := equipment.NewStore(db)
	equipmentService := equipment.NewService(
		equipmentRepo,
		equipmentRepo,
		equipmentRepo,
		equipmentRepo,
		loger,
	)

	eventRepo := event.NewStore(db)
	eventService := event.NewService(eventRepo, eventRepo, loger)

	registeredHandlers := []apphandlers.Handler{
		users.NewHandler(loger),
		webhandlers.NewHandler(userService, otpService, sessionService, menuService, eventService, venueService, equipmentService, cfg.Isdebug, loger, webhandlers.MailConfig{
			Host:     cfg.SMTP.Host,
			Port:     cfg.SMTP.Port,
			Username: cfg.SMTP.Username,
			Password: cfg.SMTP.Password,
			From:     cfg.SMTP.From,
		}),
		menu.NewHandler(menuService, *userService, sessionService, loger),
		venue.NewHandler(venueService, equipmentService, *userService, sessionService, loger),
		equipment.NewHandler(equipmentService, *userService, sessionService, loger),
	}

	for _, handler := range registeredHandlers {
		handler.Register(router)
	}

	loger.Info("handlers registered")

	start(router, cfg)
}

func start(router *httprouter.Router, cfg config.Config) {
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
