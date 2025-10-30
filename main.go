package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type TaxData struct {
	Base  string             `json:"base"`
	Date  string             `json:"date"`
	Rates map[string]float64 `json:"rates"`
}

func checkErr(msg string, err error) {
	if err != nil {
		fmt.Println(msg, err)
		return
	}
}

func main() {
	f, err := os.Open("tax.json")

	checkErr("Error opening file:", err)
	defer f.Close()

	b, err := io.ReadAll(f)
	checkErr("Error reading file:", err)

	var result TaxData
	err = json.Unmarshal(b, &result)
	checkErr("Error unmarshaling JSON:", err)

	if len(os.Args) < 3 {
		fmt.Println("Digite os argumentos corretamente: ./convert <valor> <moeda>")
		return
	}

	value := os.Args[1]
	currency := os.Args[2]

	rate, ok := result.Rates[strings.ToUpper(currency)]

	if !ok {
		fmt.Println("Moeda não suportada.")
		return
	}

	converted, err := strconv.ParseFloat(value, 64)

	if err != nil {
		fmt.Println("Digite um valor numérico válido.")
		return
	}

	converted = converted * rate
	fmt.Printf("%.2f\n", converted)
}
