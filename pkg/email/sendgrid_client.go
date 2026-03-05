package email

import (
	"fmt"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

type SendGridClient struct {
	APIKey    string
	FromEmail string
	FromName  string
	Client    *sendgrid.Client
}

type EmailData struct {
	To           string
	ToName       string
	Subject      string
	PlainContent string
	HTMLContent  string
	TemplateID   string
	TemplateData map[string]interface{}
}

func NewSendGridClient(apiKey, fromEmail, fromName string) *SendGridClient {
	return &SendGridClient{
		APIKey:    apiKey,
		FromEmail: fromEmail,
		FromName:  fromName,
		Client:    sendgrid.NewSendClient(apiKey),
	}
}

func (c *SendGridClient) SendEmail(data EmailData) error {
	from := mail.NewEmail(c.FromName, c.FromEmail)
	to := mail.NewEmail(data.ToName, data.To)

	message := mail.NewSingleEmail(from, data.Subject, to, data.PlainContent, data.HTMLContent)

	// If using template
	if data.TemplateID != "" {
		message.SetTemplateID(data.TemplateID)

		// Add template data if provided
		if data.TemplateData != nil {
			for k, v := range data.TemplateData {
				message.Personalizations[0].SetDynamicTemplateValue(k, v)
			}
		}
	}

	response, err := c.Client.Send(message)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	if response.StatusCode >= 400 {
		return fmt.Errorf("sendgrid returned error status: %d, body: %s", response.StatusCode, response.Body)
	}

	return nil
}

func (c *SendGridClient) SendPayoutConfirmation(toEmail, toName string, amount float64, reference string) error {
	subject := "Payment Confirmation - Student Disbursement System"
	htmlContent := fmt.Sprintf(`
        <html>
        <body>
            <h2>Payment Confirmation</h2>
            <p>Dear %s,</p>
            <p>Your monthly payout of <strong>₦%.2f</strong> has been successfully processed.</p>
            <p>Reference: %s</p>
            <p>Thank you for being a valued student.</p>
            <br>
            <p>Best regards,<br>Student Disbursement Team</p>
        </body>
        </html>
    `, toName, amount, reference)

	plainContent := fmt.Sprintf("Payment Confirmation: Your monthly payout of ₦%.2f has been processed. Reference: %s", amount, reference)

	return c.SendEmail(EmailData{
		To:           toEmail,
		ToName:       toName,
		Subject:      subject,
		PlainContent: plainContent,
		HTMLContent:  htmlContent,
	})
}

func (c *SendGridClient) SendPaymentFailedAlert(toEmail, toName string, amount float64, reason string) error {
	subject := "Payment Failed - Action Required"
	htmlContent := fmt.Sprintf(`
        <html>
        <body>
            <h2>Payment Failed</h2>
            <p>Dear %s,</p>
            <p>Your monthly payout of <strong>₦%.2f</strong> could not be processed.</p>
            <p>Reason: %s</p>
            <p>Please update your bank details or contact the finance department.</p>
            <br>
            <p>Best regards,<br>Student Disbursement Team</p>
        </body>
        </html>
    `, toName, amount, reason)

	return c.SendEmail(EmailData{
		To:          toEmail,
		ToName:      toName,
		Subject:     subject,
		HTMLContent: htmlContent,
	})
}
