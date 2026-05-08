package main

import (
	"context"
	"flag"
	"log"
	"os"
	"superindo/connection/database"
	"superindo/connection/database/migration"
	"superindo/connection/database/seed"
	"superindo/internal/router"
	"superindo/internal/tools"

	"superindo/docs"

	"github.com/gin-gonic/gin"
)

func init() {
	tools.LoadEnv()
}

// @title           API TECHNICAL TEST SUPER INDO
// @version         1.0
// @description     Ini adalah dokumentasi API untuk sistem manajemen wallet.
// @termsOfService  http://swagger.io/terms/
// @BasePath /api/v1
func main() {
	r := gin.Default()
	ctx := context.Background()

	migrateF := flag.Bool("m", false, "run migration table")
	seedF := flag.Bool("s", false, "run seeder data (seeder)")
	flag.Parse()

	db := database.InitDB()
	if db == nil {
		log.Fatal("database not connected.")
		os.Exit(1)
	}

	rdb := database.InitRedis(ctx)
	if rdb == nil {
		log.Fatal("redis not connected.")
		os.Exit(1)
	}

	if *migrateF {
		migration.RunMigration(db)
	}

	if *seedF {
		seed.SeedData(db)
	}

	docs.SwaggerInfo.BasePath = "/" + os.Getenv("PREFIX_API")

	rh := &router.Handler{
		DB:  db,
		RDB: rdb,
		R:   r,
		CTX: ctx,
	}

	rh.Routes()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Default port if not set
	}

	r.Run(":" + port)
}
