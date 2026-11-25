package main

import "fmt"

type Notifier interface {
	Notify(message string)
}

type SMSNotification struct {
	phone int
}

func (smsNotification SMSNotification) Notify(message string) {
	fmt.Printf("Phone number %v, Message: %v\n", smsNotification.phone, message)
}

type EmailNotification struct {
	email string
}

func (emailNotification EmailNotification) Notify(message string) {
	fmt.Printf("Email Id %v, Message %v\n", emailNotification.email, message)
}

func sendNotification(notifier Notifier, message string) {
	notifier.Notify(message)
}
func main() {
	email := EmailNotification{email: "abc@gmail.com"}
	sms := SMSNotification{phone: 1234567890}
	sendNotification(email, "Email")
	sendNotification(sms, "SMS")
}
