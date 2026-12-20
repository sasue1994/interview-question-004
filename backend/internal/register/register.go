package register

import (
	"backend/internal/register/model"
	"backend/internal/register/repository"
	"backend/internal/register/service"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRegisterRouter(db *sql.DB) *service.ResigerService {

	//Init db and business
	repo := repository.NewRepository(db)
	svc := service.NewResigerService(repo)

	return svc
}

func RegisterRouter(r *gin.RouterGroup, db *sql.DB) {

	svc := NewRegisterRouter(db)

	r.GET("/Hello", func(ctx *gin.Context) {

		ctx.JSON(http.StatusOK, "Hello Sawadeeka")
	})

	r.POST("/customer", func(ctx *gin.Context) {

		var body model.Customer

		if err := ctx.ShouldBindBodyWithJSON(&body); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		result, err := svc.NewCustomerService(ctx.Request.Context(), body)

		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		ctx.JSON(http.StatusCreated, result)
	})

}
