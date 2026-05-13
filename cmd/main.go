package main

import (
	"context"
	"os"
	"safepin/internal/config"
	"safepin/internal/db"
	"safepin/internal/handler"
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

	s := gin.Default()
	s.LoadHTMLGlob("frontend/templates/*")
	s.GET("/", handler.IndexPage)
	s.GET("/messages/:slug", handler.MessagePage)

	s.POST("/api/messages", handler.PostMessage(DB))
	s.GET("/api/messages/:slug", handler.GetMessage(DB))

	s.Run(":8080")

}
