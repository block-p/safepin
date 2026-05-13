package main

import (
	"context"
	"os"
	"safepin/internal/config"
	"safepin/internal/db"
	"safepin/internal/handler"
	"safepin/internal/middlewares/throtteler"
	"safepin/internal/model"

	"github.com/gin-gonic/gin"
)

var DB = new(db.DB)

func init() {

	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	config.InitEnvs(dir, ".env")
	DB = db.NewDb(context.Background(), model.Models)
	DB.MigrateAll()
}

func main() {
	thMiddleware := throtteler.NewRatelimiter(1, 1)

	s := gin.Default()
	s.LoadHTMLGlob("frontend/templates/*")
	s.GET("/", handler.IndexPage)
	s.GET("/messages/:slug", handler.MessagePage)

	apiHandler := s.Group("/api")
	apiHandler.Use(thMiddleware())

	apiHandler.POST("/messages", handler.PostMessage(DB))
	apiHandler.GET("/messages/:slug", handler.GetMessage(DB))

	s.Run(":8080")

}
