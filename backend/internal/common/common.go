package common

import (
	"backend/internal/common/repository"
	"backend/internal/common/service"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRegisterRouter(db *sql.DB) *service.CommonService {

	//Init db and business
	repo := repository.NewCommonRepository(db)
	svc := service.NewCommonService(repo)

	return svc
}

func RegisterRouter(r *gin.RouterGroup, db *sql.DB) {

	svc := NewRegisterRouter(db)

	api := r.Group("common")

	api.GET("/occuptionInfo", func(ctx *gin.Context) {

		groupCode := ctx.Query("groupCode")

		if groupCode == "" {

			ctx.JSON(http.StatusBadRequest,
				gin.H{"error": "groupCode is required"})
			return
		}

		result, err := svc.GetCommonCode(ctx.Request.Context(), groupCode)

		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		ctx.JSON(http.StatusOK, result)
	})

}
