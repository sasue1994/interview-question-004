package main

import (
	"backend/internal/common"
	"backend/internal/register"
	"backend/pkg/db"
	"database/sql"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

var database *sql.DB

func main() {

	//Connect DB

	database, err := db.InitDb()

	if err != nil {
		log.Fatal("DB init done", err)
	}

	defer database.Close()

	//start  gin
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:4200",
		},
		AllowMethods: []string{
			"GET", "POST", "PUT", "DELETE", "OPTIONS",
		},
		AllowHeaders: []string{
			"Origin", "Content-Type", "Authorization",
		},
	}))

	// Register
	ServiceInit(r, database)

	log.Println("Server Staring...")

	if err := r.Run(":8080"); err != nil {
		log.Fatal("Server failed:", err)
	}
}

func ServiceInit(r *gin.Engine, db *sql.DB) {

	gRout := r.Group("/api/v1")

	register.RegisterRouter(gRout, db)

	common.RegisterRouter(gRout, db)
}
