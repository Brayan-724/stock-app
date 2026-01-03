package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"stock-app-backend/backend"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/render"
  "github.com/gin-contrib/cors"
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
	router.Use(cors.Default())
	router.POST("/refresh-data", refreshData)
	router.GET("/list", listData)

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

type Filters struct {
	Ticker    *string
	Company   *string
	Rating    *string
	TargetMin *float32
	TargetMax *float32
	ChangeMin *float32
	ChangeMax *float32
	Limit     *uint32
	Offset    *uint32
	Sort      *string
	Order     *string
}

func getQueryString(c *gin.Context, name string) *string {
	value, _ := c.GetQuery(name)
	if value == "" {
		return nil
	}

	return &value
}

func getQueryFloat(c *gin.Context, name string) *float32 {
	value, _ := c.GetQuery(name)
	if value == "" {
		return nil
	}

	parsed, err := strconv.ParseFloat(value, 32)
	if err != nil {
		log.Println("[WARN] invalid float", name, ":", value)
		return nil
	}

	v := float32(parsed)

	return &v
}

func getQueryUint(c *gin.Context, name string) *uint32 {
	value, _ := c.GetQuery(name)
	if value == "" {
		return nil
	}

	parsed, err := strconv.ParseUint(value, 10, 32)
	if err != nil {
		log.Println("[WARN] invalid uint", name, ":", value)
		return nil
	}

	v := uint32(parsed)

	return &v
}

func listData(c *gin.Context) {
	filters := Filters{
		Ticker:    getQueryString(c, "ticker"),
		Company:   getQueryString(c, "company"),
		Rating:    getQueryString(c, "rating"),
		TargetMin: getQueryFloat(c, "target_min"),
		TargetMax: getQueryFloat(c, "target_max"),
		ChangeMin: getQueryFloat(c, "change_min"),
		ChangeMax: getQueryFloat(c, "change_max"),
		Limit:     getQueryUint(c, "limit"),
		Offset:    getQueryUint(c, "offset"),
		Sort:      getQueryString(c, "sort"),
		Order:     getQueryString(c, "order"),
	}

	var limit uint32 = 50
	if filters.Limit != nil {
		limit = min(limit, *filters.Limit)
	}

	var offset uint32 = 0
	if filters.Offset != nil {
		offset = *filters.Offset
	}

	builder := backend.QueryBuilder{}

	builder.Append(`
		SELECT
			ticker,
			target_from,
			target_to,
			company,
			rating_from,
			rating_to,
			time
		FROM
			stock_market
		`)

	// Nasty hack, I need to start the where clause but maybe not used.
	// So, add a dummy check
	builder.Append(" WHERE 1=1 ")

	if filters.Ticker != nil {
		builder.Append(" AND ticker LIKE ", *filters.Ticker+"%")
	}

	if filters.Sort != nil {
		order := "DESC"

		if filters.Order != nil {
			if strings.ToLower(*filters.Order) == "asc" {
				order = "ASC"
			}
		}

		switch *filters.Sort {
		case "ticker":
			builder.Append(" ORDER BY ticker " + order)
		case "target_from":
			builder.Append(" ORDER BY target_from " + order)
		case "target_to":
			builder.Append(" ORDER BY target_to " + order)
		case "company":
			builder.Append(" ORDER BY company " + order)
		case "rating_from":
			builder.Append(" ORDER BY rating_from " + order)
		case "rating_to":
			builder.Append(" ORDER BY rating_to " + order)
		case "time":
			builder.Append(" ORDER BY time " + order)
		default:
			log.Println("[ERROR] Unexpected sort param:", *filters.Sort)
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid sort field"})
			return
		}
	}

	builder.Append(" LIMIT ", limit)
	builder.Append(" OFFSET ", offset)

	log.Println(builder.Sql)
	log.Println(builder.Args...)

	rows, err := db.Query(builder.Sql, builder.Args...)

	if err != nil {
		log.Println("[ERROR] Select Query failed:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Cannot retrieve data"})
		return
	}

	market := []backend.StockTicker{}

	for rows.Next() {
		ticker := backend.StockTicker{}

		err := rows.Scan(
			&ticker.Ticker,
			&ticker.TargetFrom,
			&ticker.TargetTo,
			&ticker.Company,
			&ticker.RatingFrom,
			&ticker.RatingTo,
			&ticker.Time,
		)

		if err != nil {
			log.Println("[ERROR] Query scan failed:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Cannot retrieve data"})
			return
		}

		market = append(market, ticker)
	}

	c.Render(http.StatusOK, render.JSON{Data: market})
}
