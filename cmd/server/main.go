package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/inyourT/todo_api/internal/app/handler"
	"github.com/inyourT/todo_api/internal/app/router"
	"github.com/inyourT/todo_api/internal/app/service"
	"github.com/inyourT/todo_api/internal/config"
	"github.com/inyourT/todo_api/internal/connection"
	"github.com/inyourT/todo_api/internal/middleware"
	"github.com/inyourT/todo_api/internal/repository"
)

func main() {
	cnf := config.Get()
	dbConnection := connection.GetDatabase(cnf.Database)
	connection.AutoMigrate(dbConnection)

	app := gin.Default()
	app.Use(middleware.ErrorHandler())

	customerRepo := repository.NewCustomer(dbConnection)
	customerService := service.NewCustomer(customerRepo)
	customerHandler := handler.NewCustomerHandler(customerService)

	router.CustomerRouter(app, customerHandler)

	addr := cnf.Server.Host + ":" + cnf.Server.Port
	log.Println("server running at", addr)

	if err := app.Run(addr); err != nil {
		log.Fatal(err)
	}
}
