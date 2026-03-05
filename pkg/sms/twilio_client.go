package sms

import (
	"fmt"

	"github.com/twilio/twilio-go"
	twilioApi "github.com/twilio/twilio-go/rest/api/v2010"
)

type TwilioClient struct {
	AccountSID string
	AuthToken  string
	FromNumber string
	Client     *twilio.RestClient
}

func NewTwilioClient(accountSID, authToken, fromNumber string) *TwilioClient {
	client := twilio.NewRestClientWithParams(twilio.ClientParams{
		Username: accountSID,
		Password: authToken,
	})

	return &TwilioClient{
		AccountSID: accountSID,
		AuthToken:  authToken,
		FromNumber: fromNumber,
		Client:     client,
	}
}

func (c *TwilioClient) SendSMS(to, message string) error {
	params := &twilioApi.CreateMessageParams{}
	params.SetTo(to)
	params.SetFrom(c.FromNumber)
	params.SetBody(message)

	resp, err := c.Client.Api.CreateMessage(params)
	if err != nil {
		return fmt.Errorf("failed to send SMS: %w", err)
	}

	if resp.ErrorMessage != nil {
		return fmt.Errorf("twilio error: %s", *resp.ErrorMessage)
	}

	return nil
}

func (c *TwilioClient) SendPaymentNotification(to, name string, amount float64) error {
	message := fmt.Sprintf("Hello %s, your monthly payout of ₦%.2f has been processed successfully. Thank you.", name, amount)
	return c.SendSMS(to, message)
}

func (c *TwilioClient) SendPaymentAlert(to, name string, amount float64, status string) error {
	message := fmt.Sprintf("Alert for %s: Your payment of ₦%.2f is %s. Please check your dashboard for details.", name, amount, status)
	return c.SendSMS(to, message)
}
