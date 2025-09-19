package main

import (
	"go_final_project/pkg/api"
	"go_final_project/pkg/db"
	"go_final_project/pkg/server"
	"log"
)

func main() {

	api.Init()

	if err := db.Init("scheduler.db"); err != nil {
		log.Fatalf("error with BD: %v", err)
	}
	defer db.DB.Close()

	server.Start()

}
