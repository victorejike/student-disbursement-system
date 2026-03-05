package payment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"student-disbursement-system/internal/models"
)

type FlutterwaveClient struct {
	SecretKey  string
	BaseURL    string
	HTTPClient *http.Client
}

type FlutterwaveTransferRequest struct {
	AccountBank   string  `json:"account_bank"`
	AccountNumber string  `json:"account_number"`
	Amount        float64 `json:"amount"`
	Narration     string  `json:"narration"`
	Currency      string  `json:"currency"`
	Reference     string  `json:"reference"`
	CallbackURL   string  `json:"callback_url"`
	DebitCurrency string  `json:"debit_currency"`
}

type FlutterwaveResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func NewFlutterwaveClient(secretKey string) *FlutterwaveClient {
	return &FlutterwaveClient{
		SecretKey: secretKey,
		BaseURL:   "https://api.flutterwave.com/v3",
		HTTPClient: &http.Client{
			Timeout: time.Second * 30,
		},
	}
}

func (c *FlutterwaveClient) InitiateTransfer(student *models.Student, amount float64, reference, narration string) (string, error) {
	transfer := FlutterwaveTransferRequest{
		AccountBank:   student.BankCode,
		AccountNumber: student.BankAccountNo,
		Amount:        amount,
		Narration:     narration,
		Currency:      "NGN",
		Reference:     reference,
		CallbackURL:   "https://your-api.com/webhook/flutterwave",
		DebitCurrency: "NGN",
	}

	body, err := json.Marshal(transfer)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", c.BaseURL+"/transfers", bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+c.SecretKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var response FlutterwaveResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", err
	}

	if response.Status != "success" {
		return "", fmt.Errorf("flutterwave error: %s", response.Message)
	}

	data, ok := response.Data.(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid response data")
	}

	id, ok := data["id"].(float64)
	if !ok {
		return "", fmt.Errorf("transaction ID not found")
	}

	return fmt.Sprintf("%.0f", id), nil
}

func (c *FlutterwaveClient) VerifyTransfer(transactionID string) (string, error) {
	req, err := http.NewRequest("GET", c.BaseURL+"/transfers/"+transactionID, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+c.SecretKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var response FlutterwaveResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", err
	}

	if response.Status != "success" {
		return "", fmt.Errorf("flutterwave verification error: %s", response.Message)
	}

	data, ok := response.Data.(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid response data")
	}

	status, ok := data["status"].(string)
	if !ok {
		return "", fmt.Errorf("status not found")
	}

	return status, nil
}
