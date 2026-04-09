package main

import (
	"context"
	"day-3/config"
	"day-3/controller"
	driverController "day-3/controller/driver"
	orderController "day-3/controller/order"
	rewardController "day-3/controller/reward"
	"day-3/helper"
	driverModule "day-3/module/driver"
	orderModule "day-3/module/order"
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

	redisClient := config.NewRedisConnection()
	if redisClient != nil {
		defer redisClient.Close()
	}

	bootstrapCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := config.BootstrapDatabase(bootstrapCtx, db); err != nil {
		log.Fatalf("bootstrap database: %v", err)
	}

	repositoryData := repository.InitRepository(db)
	inventoryCache := helper.NewRedisInventoryCache(redisClient, 5*time.Minute)
	orderTempStore := helper.NewRedisOrderTempStore(redisClient)

	driverService := driverModule.NewModule(repositoryData.Driver, inventoryCache)
	orderService := orderModule.NewModule(repositoryData.Driver, repositoryData.Order, orderTempStore)
	rewardService := rewardModule.NewModule(repositoryData.Reward, inventoryCache)

	controllerData := controller.Controller{
		Driver: driverController.NewController(driverService),
		Order:  orderController.NewController(orderService),
		Reward: rewardController.NewController(rewardService),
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
