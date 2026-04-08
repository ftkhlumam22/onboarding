package main

import (
	"context"
	"day-3/config"
	"day-3/controller"
	driverController "day-3/controller/driver"
	rewardController "day-3/controller/reward"
	"day-3/module"
	driverModule "day-3/module/driver"
	rewardModule "day-3/module/reward"
	"day-3/repository"
	"day-3/router"
	"fmt"
	"github.com/go-chi/chi/v5"
	"log"
	"net/http"
	"time"
)

func main() {
	db := config.NewDatabaseConnection()
	defer db.Close()

	bootstrapCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := config.BootstrapDatabase(bootstrapCtx, db); err != nil {
		log.Fatalf("bootstrap database: %v", err)
	}

	repositoryData := repository.InitRepository(db)
	modules := module.Module{
		Driver: driverModule.NewModule(repositoryData),
		Reward: rewardModule.NewModule(repositoryData),
	}

	controllerData := controller.Controller{
		Driver: driverController.NewController(modules),
		Reward: rewardController.NewController(modules),
	}

	allRoute := router.NewRouter(controllerData, chi.NewRouter())

	server := http.Server{
		Addr:         ":3333",
		Handler:      allRoute.CollectRouter(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	fmt.Println("running localhost:3333")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("start server: %v", err)
	}
}
