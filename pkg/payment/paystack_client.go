package payment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"student-disbursement-system/internal/models"
)

type PaystackClient struct {
	SecretKey  string
	BaseURL    string
	HTTPClient *http.Client
}

type PaystackTransferRecipient struct {
	Type          string `json:"type"`
	Name          string `json:"name"`
	AccountNumber string `json:"account_number"`
	BankCode      string `json:"bank_code"`
	Currency      string `json:"currency"`
}

type PaystackTransferRequest struct {
	Source    string `json:"source"`
	Amount    int    `json:"amount"` // in kobo
	Recipient string `json:"recipient"`
	Reason    string `json:"reason"`
	Reference string `json:"reference"`
}

type PaystackResponse struct {
	Status  bool        `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type PaystackTransferData struct {
	Reference    string      `json:"reference"`
	Amount       int         `json:"amount"`
	Currency     string      `json:"currency"`
	Source       string      `json:"source"`
	Reason       string      `json:"reason"`
	Recipient    interface{} `json:"recipient"`
	Status       string      `json:"status"`
	TransferCode string      `json:"transfer_code"`
	Id           int         `json:"id"`
	CreatedAt    time.Time   `json:"createdAt"`
}

func NewPaystackClient(secretKey string) *PaystackClient {
	return &PaystackClient{
		SecretKey: secretKey,
		BaseURL:   "https://api.paystack.co",
		HTTPClient: &http.Client{
			Timeout: time.Second * 30,
		},
	}
}

func (c *PaystackClient) CreateTransferRecipient(student *models.Student) (string, error) {
	recipient := PaystackTransferRecipient{
		Type:          "nuban",
		Name:          student.BankAccountName,
		AccountNumber: student.BankAccountNo,
		BankCode:      student.BankCode,
		Currency:      "NGN",
	}

	body, err := json.Marshal(recipient)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", c.BaseURL+"/transferrecipient", bytes.NewBuffer(body))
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

	var response PaystackResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", err
	}

	if !response.Status {
		return "", fmt.Errorf("paystack error: %s", response.Message)
	}

	data, ok := response.Data.(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid response data format")
	}

	recipientCode, ok := data["recipient_code"].(string)
	if !ok {
		return "", fmt.Errorf("recipient_code not found in response")
	}

	return recipientCode, nil
}

func (c *PaystackClient) InitiateTransfer(amount float64, recipientCode, reference, reason string) (*PaystackTransferData, error) {
	// Convert to kobo (multiply by 100)
	amountInKobo := int(amount * 100)

	transfer := PaystackTransferRequest{
		Source:    "balance",
		Amount:    amountInKobo,
		Recipient: recipientCode,
		Reason:    reason,
		Reference: reference,
	}

	body, err := json.Marshal(transfer)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", c.BaseURL+"/transfer", bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.SecretKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	fmt.Println(string(bodyBytes))

	var response struct {
		Status  bool                 `json:"status"`
		Message string               `json:"message"`
		Data    PaystackTransferData `json:"data"`
	}

	if err := json.Unmarshal(bodyBytes, &response); err != nil {
		return nil, err
	}

	if !response.Status {
		return nil, fmt.Errorf("paystack transfer error: %s", response.Message)
	}

	return &response.Data, nil
}

func (c *PaystackClient) VerifyTransfer(reference string) (*PaystackTransferData, error) {
	req, err := http.NewRequest("GET", c.BaseURL+"/transfer/"+reference, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.SecretKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response struct {
		Status  bool                 `json:"status"`
		Message string               `json:"message"`
		Data    PaystackTransferData `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	if !response.Status {
		return nil, fmt.Errorf("paystack verification error: %s", response.Message)
	}

	return &response.Data, nil
}

func (c *PaystackClient) GetBalance() (float64, error) {
	req, err := http.NewRequest("GET", c.BaseURL+"/balance", nil)
	if err != nil {
		return 0, err
	}

	req.Header.Set("Authorization", "Bearer "+c.SecretKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	var response struct {
		Status  bool          `json:"status"`
		Message string        `json:"message"`
		Data    []interface{} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return 0, err
	}

	if !response.Status || len(response.Data) == 0 {
		return 0, fmt.Errorf("failed to get balance")
	}

	balanceData, ok := response.Data[0].(map[string]interface{})
	if !ok {
		return 0, fmt.Errorf("invalid balance data")
	}

	balance, ok := balanceData["balance"].(float64)
	if !ok {
		return 0, fmt.Errorf("balance not found")
	}

	// Convert from kobo to naira
	return balance / 100, nil
}
