package mailer

import "net/smtp"

func SendMail(to, subject, body string) error {

	from := "no-reply@example.com"
	smtpHost := "localhost"
	smtpPort := "1025"

	message := []byte(
		"From: " + from + "\r\n" +
			"To: " + to + "\r\n" +
			"Subject: " + subject + "\r\n\r\n" +
			body,
	)

	return smtp.SendMail(
		smtpHost+":"+smtpPort,
		nil,
		from,
		[]string{to},
		message,
	)
}
