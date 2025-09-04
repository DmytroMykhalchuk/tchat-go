package utils

import (
	"bytes"
	"html/template"
	"os"
	"strconv"

	"gopkg.in/gomail.v2"
)

type Mail struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	Name     string
	dialer   *gomail.Dialer
}

func InitEmail() *Mail {
	port, _ := strconv.Atoi(os.Getenv("MAIL_PORT"))
	dialer := gomail.NewDialer(
		os.Getenv("MAIL_HOST"),
		port,
		os.Getenv("MAIL_USERNAME"),
		os.Getenv("MAIL_PASSWORD"),
	)

	return &Mail{
		Host:     os.Getenv("MAIL_HOST"),
		Port:     port,
		Username: os.Getenv("MAIL_USERNAME"),
		Password: os.Getenv("MAIL_PASSWORD"),
		From:     os.Getenv("MAIL_FROM_ADDRESS"),
		Name:     os.Getenv("MAIL_FROM_NAME"),
		dialer:   dialer,
	}
}

func (m *Mail) Send(to string, subject string, plainText string, htmlText string) error {
	msg := gomail.NewMessage()
	msg.SetHeader("From", m.Name+" <"+m.From+">")
	msg.SetHeader("To", to)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/plain", plainText)
	msg.AddAlternative("text/html", htmlText)

	return m.dialer.DialAndSend(msg)
}


func (m *Mail) parseTemplate(templatePath string, data interface{}) (string, error) {
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err = tmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func (m *Mail) SendTemplate(to string, subject string, templatePath string, data interface{}) error {
	body, err := m.parseTemplate(templatePath, data)
	if err != nil {
		return err
	}

	msg := gomail.NewMessage()
	msg.SetHeader("From", m.Name+" <"+m.From+">")
	msg.SetHeader("To", to)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/html", body)

	return m.dialer.DialAndSend(msg)
}