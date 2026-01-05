package main 

import (
	"log"

	"gin3/internal/router"
	"gin3/internal/config"
)

func main() {
	cfg := config.Load()

	r := router.SetupRouter()

	// log.Printf(
	// 	"Starting %s in % s mode on port %s",
	// 	cfg.AppName,
	// 	cfg.Env,
	// 	cfg.Port,
	// )
	r.Run(":" + cfg.Port)
}