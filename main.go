package main

import (
	"log"
	"scale_backend/config"
	"scale_backend/routes"
)

func main() {

	if err := config.InitConfig(); err != nil {
		log.Fatal(err)
	}
	routes.Init()

}
