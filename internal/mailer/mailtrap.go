package mailer

import (
	"bytes"
	"errors"
	gomail "gopkg.in/mail.v2"
	"text/template"
)

type MailTrapClient struct {
	fromEmail string
	apiKey    string
}

func NewMailTrapClient(apiKey, fromEmail string) (*MailTrapClient, error) {
	if apiKey == "" {
		return &MailTrapClient{}, errors.New("api key is missing")
	}
	return &MailTrapClient{
		fromEmail: fromEmail,
		apiKey:    apiKey,
	}, nil
}

func (m *MailTrapClient) Send(templateFile string, username string, email string, data any, isSandBox bool) (int, error) {
	//template pasing and building
	tmpl, err := template.ParseFS(Fs, "templates/"+templateFile)
	if err != nil {
		return -1, err
	}
	subject := new(bytes.Buffer)
	err = tmpl.ExecuteTemplate(subject, "subject", data)
	if err != nil {
		return -1, err
	}
	body := new(bytes.Buffer)
	err = tmpl.ExecuteTemplate(body, "body", data)
	if err != nil {
		return -1, err
	}

	// Create a new message
	message := gomail.NewMessage()

	// Set email headers
	message.SetHeader("From", m.fromEmail)
	message.SetHeader("To", email)
	message.SetHeader("Subject", subject.String())

	// Set the HTML version of the email
	message.AddAlternative("text/html", body.String())

	// Set up the SMTP dialer
	dialer := gomail.NewDialer("live.smtp.mailtrap.io", 587, "api", m.apiKey)

	if err := dialer.DialAndSend(message); err != nil {
		return -1, err
	}

	return 200, nil

}
