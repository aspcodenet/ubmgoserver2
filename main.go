package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type names struct {
	First  string
	Second string
	Third  string
}

func loadNames() names {
	get := func(key, fallback string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		return fallback
	}
	return names{
		First:  get("FAVORITE_1", "Stefan"),
		Second: get("FAVORITE_2", "Mia"),
		Third:  get("FAVORITE_3", "Kalle"),
	}
}

func main() {
	// .env används lokalt. I Kubernetes sätts riktiga miljövariabler och då finns ingen .env.
	if err := godotenv.Load(); err != nil {
		log.Println("Ingen .env-fil hittades, använder miljövariabler")
	}

	n := loadNames()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}

	router := gin.Default()
	router.LoadHTMLGlob("templates/*")

	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"Names": n,
		})
	})

	router.GET("/health", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	log.Printf("Servern lyssnar på :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
