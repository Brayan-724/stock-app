package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/malaschitz/randomForest"
)

func main() {
	file, err := os.ReadFile("./dataset.json")
	if err != nil {
		log.Fatal("Cannot load dataset", err, "\nFollow instructions described in the README")
	}

	var dataset TickerData

	if err := json.Unmarshal(file, &dataset); err != nil {
		log.Fatal("Invalid dataset", err)
	}

	xData := [][]float64{}
	yData := []int{}
	for i, indicator := range dataset.Indicators {
		if i == 0 {
			continue
		}

		prevIndicator := dataset.Indicators[i-1]

		x := prevIndicator.ToInputData(&dataset.Meta)
		y := Bool2int(indicator.Close > indicator.Open)
		xData = append(xData, x)
		yData = append(yData, y)
	}

	forest := randomforest.Forest{}
	forest.Data = randomforest.ForestData{X: xData, Class: yData}
	//test

	test := func(data []float64) {
		fmt.Println("----------------------------------")
		fmt.Println("Data      ", data)
		fmt.Println("Result    ", data[0]+data[1])
		fmt.Println()
		printVote("Vote      ", forest.Vote(data))
		fmt.Println()
		printVote("WeightVote", forest.WeightVote(data))
	}

	for i := range 10 {
		fmt.Println("Train Epoch", i)

		forest.TrainX(1_000)

		test(dataset.Indicators[len(dataset.Indicators)-2].ToInputData(&dataset.Meta))
	}

}

func printVote(title string, vote []float64) {
	maxIndex, maxValue := 0, 0.0

	for i, d := range vote {
		if d > maxValue {
			maxIndex = i
			maxValue = d
		}
	}

	fmt.Println(title, vote)
	fmt.Println("Most:", maxIndex)
}

type TickerData struct {
	Meta       Meta        `json:"meta"`
	Indicators []Indicator `json:"indicators"`
}

type Meta struct {
	Symbol             string  `json:"symbol"`
	Name               string  `json:"shortName"`
	FirstTrade         int32   `json:"firstTradeDate"`
	RegularMarketPrice float64 `json:"regularMarketPrice"`
	AnnualHigh         float64 `json:"fiftyTwoWeekHigh"`
	AnnualLow          float64 `json:"fiftyTwoWeekLow"`
	RegularDayHigh     float64 `json:"regularMarketDayHigh"`
	RegularDayLow      float64 `json:"regularMarketDayLow"`
	RegularVolume      float64 `json:"regularMarketVolume"`
	PreviousClose      float64 `json:"chartPreviousClose"`
}

type Indicator struct {
	Low    float64 `json:"low"`
	High   float64 `json:"high"`
	Volume float64 `json:"volume"`
	Open   float64 `json:"open"`
	Close  float64 `json:"close"`
}

func (i *Indicator) ToInputData(meta *Meta) []float64 {
	return []float64{
		i.Volume,
		i.Low, i.High,
		i.Open, i.Close,

		i.Volume - float64(meta.RegularVolume),
		i.High - meta.RegularDayHigh,
		i.Low - meta.RegularDayLow,

		i.High - meta.AnnualHigh,
		i.Low - meta.AnnualLow,
	}
}

// https://dev.to/chigbeef_77/bool-int-but-stupid-in-go-3jb3
func Bool2int(b bool) int {
	// The compiler currently only optimizes this form.
	// See issue 6011.
	var i int
	if b {
		i = 1
	} else {
		i = 0
	}
	return i
}
