package payment

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type BankBulkClient struct {
	APIKey     string
	BaseURL    string
	SecretKey  string
	HTTPClient *http.Client
}

type BulkTransferItem struct {
	BankCode      string  `json:"bank_code"`
	AccountNumber string  `json:"account_number"`
	AccountName   string  `json:"account_name"`
	Amount        float64 `json:"amount"`
	Narration     string  `json:"narration"`
	Reference     string  `json:"reference"`
}

type BulkTransferRequest struct {
	BatchReference string             `json:"batch_reference"`
	Narration      string             `json:"narration"`
	Transfers      []BulkTransferItem `json:"transfers"`
}

type BankTransferResponse struct {
	Status         string      `json:"status"`
	Message        string      `json:"message"`
	BatchReference string      `json:"batch_reference"`
	Data           interface{} `json:"data"`
}

func NewBankBulkClient(apiKey, secretKey, baseURL string) *BankBulkClient {
	return &BankBulkClient{
		APIKey:    apiKey,
		SecretKey: secretKey,
		BaseURL:   baseURL,
		HTTPClient: &http.Client{
			Timeout: time.Second * 60,
		},
	}
}

func (c *BankBulkClient) generateSignature(body []byte) string {
	h := hmac.New(sha256.New, []byte(c.SecretKey))
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

func (c *BankBulkClient) InitiateBulkTransfer(transfers []BulkTransferItem, batchReference, narration string) (*BankTransferResponse, error) {
	request := BulkTransferRequest{
		BatchReference: batchReference,
		Narration:      narration,
		Transfers:      transfers,
	}

	body, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	signature := c.generateSignature(body)

	req, err := http.NewRequest("POST", c.BaseURL+"/bulk-transfers", bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("X-Signature", signature)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response BankTransferResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	if response.Status != "success" {
		return nil, fmt.Errorf("bank transfer error: %s", response.Message)
	}

	return &response, nil
}

func (c *BankBulkClient) CheckBatchStatus(batchReference string) (*BankTransferResponse, error) {
	req, err := http.NewRequest("GET", c.BaseURL+"/bulk-transfers/"+batchReference, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response BankTransferResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	return &response, nil
}
