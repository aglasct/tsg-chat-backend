package email

import (
	"fmt"
	"net/smtp"
	"os"
)

func SendVerificationCode(to, code string) error {
	host := os.Getenv("SMTP_HOST")
	port := os.Getenv("SMTP_PORT")
	username := os.Getenv("SMTP_USERNAME")
	password := os.Getenv("SMTP_PASSWORD")
	from := os.Getenv("SMTP_FROM")

	if host == "" || port == "" || username == "" || password == "" || from == "" {
		return fmt.Errorf("configuração SMTP incompleta")
	}

	subject := "Subject: CUIDADO\r\n"
	contentType := "Content-Type: text/plain; charset=UTF-8\r\n"
	body := fmt.Sprintf("Seu código é: %s\r\n\r\nVoce. Tem. 10. Minutos.", code)
	message := []byte(subject + contentType + "\r\n" + body)

	auth := smtp.PlainAuth("", username, password, host)
	return smtp.SendMail(host+":"+port, auth, from, []string{to}, message)
}
