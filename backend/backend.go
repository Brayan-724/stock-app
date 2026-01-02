package main

import (
	"fmt"
	"log"
	"net/http"

	"stock-app-backend/backend"

	"github.com/gin-gonic/gin"
	_ "github.com/joho/godotenv/autoload"
)

var db *backend.DB
var config backend.Config

func main() {
	config = backend.LoadConfig()

	var err error

	db, err = backend.ConnectDb(&config)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	router := gin.Default()
	router.POST("/refresh-data", refreshData)

	fmt.Println("Listening on \x1b[32mhttp://localhost:8080\x1b[0m")

	if err = router.Run("localhost:8080"); err != nil {
		log.Fatal("Error on http server:", err)
	}
}

// Retrieve data from provided API and store it in the DB.
//
// This endpoint is for create external automations like a
// cronjob to refresh data every hour/day/month
func refreshData(c *gin.Context) {
	authKey := c.GetHeader("Authorization")

	if authKey != config.ApiKey {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Not authorized to refresh data"})
		return
	}

	last_page := ""

	tx, err := db.Begin()
	if err != nil {
		log.Println("[ERROR] Cannot begin transaction", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Database transaction failed"})
		return
	}

	defer func() {
		log.Println("[WARN] Cancelling transaction")
		tx.Rollback()
	}()

	for {
		stockListResponse, err := backend.FetchStockList(last_page, config)
		if err != nil {
			c.JSON(err.StatusCode, gin.H{"message": err.Message})
			return
		}

		last_page = stockListResponse.NextPage

		if last_page == "" {
			break
		}

		for _, ticker := range stockListResponse.Items {
			if err := ticker.UpsertInto(&tx); err != nil {
				log.Println(ticker)
				log.Println("[ERROR] Cannot insert stock ticker", err)
				c.JSON(http.StatusInternalServerError, gin.H{"message": "Database transaction failed"})
				return
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data refreshed successfully"})
}
