package main

import (
	"fmt"
	"os"
	"strconv"
	"svix_scheduler/api"
	"svix_scheduler/persistence"
	"svix_scheduler/persistence/postgres"
	"svix_scheduler/scheduler"
	"svix_scheduler/worker"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("No .env file found, reading from environment")
	}

	port, _ := strconv.Atoi(os.Getenv("DB_PORT"))

	db, err := persistence.NewDBConnection(persistence.DBConnectionOptions{
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Host:     os.Getenv("DB_HOST"),
		Port:     port,
		Database: os.Getenv("DB_NAME"),
	})

	if err != nil {
		fmt.Println("Failed to connect to the database: " + err.Error())
	}

	err = persistence.Migrate(db)

	if err != nil {
		fmt.Println("Failed to apply migration: " + err.Error())
	}

	// Set Task persistence
	taskPersistence := postgres.NewPostgresPersistence(db)

	//Start scheduler instance
	scheduler, err := scheduler.NewScheduler(taskPersistence)

	if err != nil {
		fmt.Println("Failed to create scheduler: " + err.Error())
	}

	apiServer, err := api.NewApiServer("5942", scheduler)

	if err != nil {
		fmt.Println("Failed to create API server: " + err.Error())
	}

	tasksWorker := worker.NewWorker(taskPersistence)

	go tasksWorker.Run()

	apiServer.Start()
}
