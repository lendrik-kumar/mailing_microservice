package main

import (
	"fmt"
	"log"
	"net/smtp"
	"sync"
	"time"
)

func EmailWorker(id int, ch chan Recipient, wg *sync.WaitGroup) {
	defer wg.Done()

	for recipient := range ch {
		smtpHost := "localhost"
		smtpPort := "1025"

		// formatedMsg := fmt.Sprintf("To: %s\r\n Subject: Test Email\r\n\r\n%s\r\n", recipient.Email, "testing")
		// msg := []byte(formatedMsg)

		msg, err := ExecuteTemplate(recipient)
		if err != nil {
			fmt.Println("Error executing template:", err)
			continue
			//dlq
		}

		err = smtp.SendMail(smtpHost+":"+smtpPort, nil, "sanket@gmail.com", []string{recipient.Email}, []byte(msg))
		if err != nil {
			log.Fatal(err)
		}

		time.Sleep(50 * time.Millisecond)

		fmt.Printf("worker %d sending to %s\n", id, recipient.Email)
	}
}
