package backend

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type StockTicker struct {
	Ticker     string    `json:"ticker"`
	TargetFrom float64   `json:"target_from"`
	TargetTo   float64   `json:"target_to"`
	Company    string    `json:"company"`
	Brokerage  string    `json:"brokerage"`
	RatingFrom string    `json:"rating_from"`
	RatingTo   string    `json:"rating_to"`
	Time       time.Time `json:"time"`
}

type StockListRespose struct {
	Items    []StockTicker `json:"items"`
	NextPage string        `json:"next_page"`
}

func (ticker *StockTicker) UnmarshalJSON(b []byte) error {
	type StockTickerP struct {
		Ticker     string `json:"ticker"`
		TargetFrom string `json:"target_from"`
		TargetTo   string `json:"target_to"`
		Company    string `json:"company"`
		Brokerage  string `json:"brokerage"`
		RatingFrom string `json:"rating_from"`
		RatingTo   string `json:"rating_to"`
		Time       string `json:"time"`
	}

	var s StockTickerP
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}

	// Clean up currency format $NN,NNN.DD
	targetFrom, err := strconv.ParseFloat(strings.ReplaceAll(s.TargetFrom[1:], ",", ""), 32)
	if err != nil {
		return err
	}

	targetTo, err := strconv.ParseFloat(strings.ReplaceAll(s.TargetTo[1:], ",", ""), 32)
	if err != nil {
		return err
	}

	time, err := time.Parse(time.RFC3339Nano, s.Time)
	if err != nil {
		return err
	}

	*ticker = StockTicker{
		Ticker:     s.Ticker,
		TargetFrom: targetFrom,
		TargetTo:   targetTo,
		Company:    s.Company,
		Brokerage:  s.Brokerage,
		RatingFrom: s.RatingFrom,
		RatingTo:   s.RatingTo,
		Time:       time,
	}

	return nil
}

func (ticker *StockTicker) UpsertInto(conn Conn) error {

	// Normalized score for price, prefer higher prices
	target_score := LogBase(1.5, ticker.TargetTo) * 2

	// Normalized score for change, prefer higher absoule changes
	change := math.Abs((ticker.TargetTo/ticker.TargetFrom - 1) * 100)
	change_score := LogBase(1.3, math.Pow(change + 2, 2)/2) * 2

	rating_score := -100

	switch ticker.RatingTo {
	case "Strong-Buy":
		rating_score = 100
	case "Buy":
		rating_score = 70
	case "Market Outperform":
		rating_score = 50
	case "Sector Outperform":
		rating_score = 45
	case "Market Perform":
		rating_score = 35
	case "Sector Perform":
		rating_score = 30
	case "Outperformer":
		rating_score = 25
	case "Outperform":
		rating_score = 20
	case "Speculative Buy":
		rating_score = 10
	case "Positive":
		rating_score = 5
	case "Neutral":
		rating_score = 0
	case "Hold":
		rating_score = 0
	}


	trending_score := target_score + change_score + float64(rating_score)

	query := QueryBuilder{}
	query.Append(
		"UPSERT INTO stock_market VALUES (",
		ticker.Ticker, ",",
		ticker.TargetFrom, ",",
		ticker.TargetTo, ",",
		ticker.Company, ",",
		ticker.Brokerage, ",",
		ticker.RatingFrom, ",",
		ticker.RatingTo, ",",
		ticker.Time, ",",
		trending_score, ")",
	)

	log.Print(query.Sql, query.Args)

	_, err := conn.Exec(query.Sql, query.Args...)

	return err
}

type StockListError struct {
	StatusCode int
	Message    string
}

func FetchStockList(page string, config Config) (*StockListRespose, *StockListError) {
	req, err := http.NewRequest(http.MethodGet, config.ChallengeApi+"/list?next_page="+page, bytes.NewBuffer([]byte{}))
	if err != nil {
		log.Println("[ERROR] Cannot create request to challenge list", err)
		return nil, &StockListError{
			StatusCode: http.StatusInternalServerError,
			Message:    "Cannot create request to challenge list",
		}
	}

	req.Header.Add("Authorization", "Bearer "+config.ChallengeAccessToken)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Println("[ERROR] Cannot fetch challenge list", err)
		return nil, &StockListError{
			StatusCode: http.StatusServiceUnavailable,
			Message:    "Cannot fetch challenge list",
		}
	}

	resJson, err := io.ReadAll(res.Body)
	if err != nil {
		log.Println("[ERROR] Cannot fetch challenge list", err)
		return nil, &StockListError{
			StatusCode: http.StatusServiceUnavailable,
			Message:    "Cannot fetch challenge list",
		}
	}

	var stockListResponse StockListRespose

	if err := json.Unmarshal(resJson, &stockListResponse); err != nil {
		log.Println("[ERROR] Cannot parse challenge list", err)
		return nil, &StockListError{
			StatusCode: http.StatusServiceUnavailable,
			Message:    "Cannot parse challenge list",
		}
	}

	return &stockListResponse, nil
}
