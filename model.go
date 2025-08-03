package main

import "time"

type BaseModel struct {
	ModelType   string `json:"model_type"`
	Recipient   string `json:"recipient"`
	SenderEmail string `json:"sender_email"`
	Subject     string `json:"subject"`
}
type BybitModel struct {
	BaseModel
	Address   string  `json:"address"`
	Amount    float64 `json:"amount"`
	ChainType string  `json:"chain_type"`
	TimeStamp string  `json:"time_stamp"`
}
type BinanceModel struct {
	BaseModel
	Amount float64 `json:"amount"`
}
type PaypalModel struct {
	BaseModel
	Name          string    `json:"name"`
	Amount        string    `json:"amount"`
	TransactionId string    `json:"transaction_id"`
	Date          time.Time `json:"date"  time_format:"2006-01-02T15:04:05Z07:00"`
	Sender        string    `json:"sender"`
}

// flee awkward buzz wild blossom cram favourite century ready march trade hobby
