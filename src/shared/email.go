package shared

import (
	"bytes"
	"html/template"
	"os"

	"github.com/resend/resend-go/v3"
)

type EmailParams struct {
	To           []string
	Subject      string
	TemplatePath string
	TemplateData any
	Cc           []string
	Bcc          []string
	ReplyTo      string
}

var emailClient *resend.Client

func InitEmailClient() {
	apiKey := os.Getenv("MAILING_API_KEY")
	emailClient = resend.NewClient(apiKey)
}

func SendEmail(params EmailParams) error {
	// Parse and execute template
	tmpl, err := template.ParseFiles(params.TemplatePath)
	if err != nil {
		return err
	}

	var htmlBuffer bytes.Buffer
	if err := tmpl.Execute(&htmlBuffer, params.TemplateData); err != nil {
		return err
	}

	// Build email request
	emailRequest := &resend.SendEmailRequest{
		From:    os.Getenv("MAILING_FROM"),
		To:      params.To,
		Subject: params.Subject,
		Html:    htmlBuffer.String(),
	}

	if len(params.Cc) > 0 {
		emailRequest.Cc = params.Cc
	}
	if len(params.Bcc) > 0 {
		emailRequest.Bcc = params.Bcc
	}
	if params.ReplyTo != "" {
		emailRequest.ReplyTo = params.ReplyTo
	}

	_, err = emailClient.Emails.Send(emailRequest)
	return err
}
