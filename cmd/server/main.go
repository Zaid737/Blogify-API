package main 

import (
	"github.com/Zaid737/Blogify-API/internal/router"
	"github.com/Zaid737/Blogify-API/internal/config"
)

func main() {
	cfg := config.Load()

	r := router.SetupRouter(cfg)

	// log.Printf(
	// 	"Starting %s in % s mode on port %s",
	// 	cfg.AppName,
	// 	cfg.Env,
	// 	cfg.Port,
	// )
	r.Run(":" + cfg.Port)
}