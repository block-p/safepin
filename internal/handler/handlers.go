package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"safepin/internal/db"
	"safepin/internal/repository"
	"safepin/internal/service"
	"safepin/internal/types"

	"github.com/gin-gonic/gin"
)

func MessagePage(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "message.html", nil)
}

func IndexPage(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "index.html", nil)
}

func PostMessage(DB *db.DB) func(ctx *gin.Context) {
	return func(ctx *gin.Context) {
		var response types.CreatePasteRequest
		decoder := json.NewDecoder(ctx.Request.Body)
		decoder.Decode(&response)
		slug, err := service.GenerateUniqueSlug(*DB)
		if err != nil {
			log.Println(err)
			ctx.JSON(http.StatusInternalServerError, nil)
			return
		}

		_, err = repository.CreatMessage(ctx, DB, slug, response)
		if err != nil {
			log.Println(err)
			ctx.JSON(http.StatusInternalServerError, nil)
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"slug": slug,
		})
	}

}

func GetMessage(DB *db.DB) func(ctx *gin.Context) {
	return func(ctx *gin.Context) {
		slug := ctx.Param("slug")
		cModel, ok, err := service.CheckAccessebility(ctx, *DB, slug)
		if err != nil {
			log.Println(err)
			ctx.JSON(http.StatusInternalServerError, nil)
			return
		}
		if !ok {
			ctx.JSON(http.StatusForbidden, nil)
			return

		}
		response := types.PasteResponse{
			IV:   cModel.IV,
			Salt: cModel.Salt,
			Data: cModel.Data,
			Mode: cModel.Mode,
		}

		ctx.JSON(http.StatusOK, response)

	}
}
