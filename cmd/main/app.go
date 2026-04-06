package main

import (
	"myapp/internal/users"
	"myapp/pkg/logger"
	"net"
	"net/http"
	"time"

	"github.com/julienschmidt/httprouter"
)

func main() {
	loger := logger.GetLogger()
	loger.Info("Create router")
	router := httprouter.New()

	handler := users.NewHandler(loger)
	handler.Register(router)
	loger.Info("register user handler")
	start(router)
}

func start(router *httprouter.Router) {
	loger := logger.GetLogger()
	loger.Info("start application")

	listener, err := net.Listen("tcp", "0.0.0.0:8080")
	if err != nil {
		panic(err)
	}

	server := &http.Server{
		Handler:      router,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	loger.Fatal(server.Serve(listener))
}
