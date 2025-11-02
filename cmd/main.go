package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/gorm"

	"go-ecommerce/pkg/config"
	"go-ecommerce/internal/user"
	"go-ecommerce/internal/store"
	"go-ecommerce/internal/product"
	"go-ecommerce/internal/transaction"
	// import other modules
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, rely on environment variables")
	}

	db, err := config.ConnectDB()
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}

	// AutoMigrate models
	if err := db.AutoMigrate(&user.User{}, &store.Store{}, &product.Product{} /* add others */); err != nil {
		log.Fatal(err)
	}

	r := gin.Default()

	// register routes (contoh)
	r.POST("/register", user.RegisterHandler(db))
	r.POST("/login", user.LoginHandler(db))

	// protected routes (pakai middleware)
	// r.GET("/users/me", middleware.Auth(), user.GetProfileHandler(db))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	r.Run(":" + port)
}
