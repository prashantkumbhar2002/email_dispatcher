package main

import (
	"fmt"
	"net/smtp"
	"sync"
	"strconv"
)

func receiverWorker(id int, ch chan Recepient, wg *sync.WaitGroup) {
	defer wg.Done()
	dlq := []Recepient{}
	for recipient := range ch {
		// fmt.Printf("Worker %d received recipient: %v\n", id, recipient)
		sendEmail(id, recipient, &dlq)
	}
	if len(dlq) > 0 {
		fmt.Printf("Worker %d found %d emails in DLQ\n", id, len(dlq))
		sendEmailToDLQ(&dlq)
	}
}

func sendEmail(id int, recipient Recepient, dlq *[]Recepient) {
	fmt.Printf("Worker %d sending email to: %v\n", id, recipient)
	
	smtpHost := "localhost"
	smtpPort := 1025
	smtpFrom := "no-reply@example.com"
	smtpTo := recipient.Email
	
	// Build the email message
	emailTemplate, err := BuildEmailTemplate("email.tmpl", recipient)
	if err != nil {
		fmt.Printf("worker %d Error building email template: %v\n", id, err)
		*dlq = append(*dlq, recipient)
		return
	}

	message := []byte(fmt.Sprintf("From: %s\r\n", smtpFrom) + fmt.Sprintf("To: %s\r\n", smtpTo) +
		fmt.Sprintf("Subject: %s\r\n", "Welcome to PK's Email Dispatcher") +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/html; charset=\"UTF-8\"\r\n" +
		"\r\n" + emailTemplate)

	// Send the email
	err = smtp.SendMail( smtpHost+":"+strconv.Itoa(smtpPort),
		nil, // MailHog usually doesn't require authentication
		smtpFrom,
		[]string{smtpTo},
		message)
	if err != nil {
		fmt.Printf("Error sending email: %v\n", err)
		*dlq = append(*dlq, recipient)
		return
	}
	fmt.Printf("Email sent to: %s\n", smtpTo)
}

func sendEmailToDLQ(dlq *[]Recepient) {
	for _, recipient := range *dlq {
		fmt.Printf("Sending email to DLQ: %v\n", recipient)
		sendEmail(0, recipient, nil)
	}
}