package main

import "fmt"

// Notificaciones por SMS y Email
// https://github.com/juancsr/go-patterns/tree/main/abstract-factory/notification/types

type INotificationFactory interface {
	SendNotification()
	GetSender() ISender
}

type ISender interface {
	GetSenderMethod() string
	GetSenderChannel() string
}

type EmailNotification struct {
}

func (EmailNotification) SendNotification() {
	fmt.Println("Sending Notification vía Email")
}

func (EmailNotification) GetSender() ISender {
	return EmailNotificationSender{}
}

type SMSNotification struct {
}

func (SMSNotification) SendNotification() {
	fmt.Println("Sending Notification vía SMS")
}

func (SMSNotification) GetSender() ISender {
	return SMSNotificationSender{}
}

type EmailNotificationSender struct {
}

func (EmailNotificationSender) GetSenderMethod() string {
	return fmt.Sprintln("Email")
}

func (EmailNotificationSender) GetSenderChannel() string {
	return fmt.Sprintln("Amazon Simple Email Service (SES)")
}

type SMSNotificationSender struct {
}

func (SMSNotificationSender) GetSenderMethod() string {
	return fmt.Sprintln("SMS")
}

func (SMSNotificationSender) GetSenderChannel() string {
	return fmt.Sprintln("Twilio")
}

func getNotificationFactory(notificationType string) (INotificationFactory, error) {
	if notificationType == "SMS" {
		return SMSNotification{}, nil
	}
	if notificationType == "Email" {
		return EmailNotification{}, nil
	}
	return nil, fmt.Errorf("No Notification Type")
}

func sendNotification(f INotificationFactory) {
	f.SendNotification()
}

func getMethod(f INotificationFactory) {
	fmt.Println(f.GetSender().GetSenderMethod())
}

func getChannel(f INotificationFactory) {
	fmt.Println(f.GetSender().GetSenderChannel())
}

func main() {
	smsFactory, _ := getNotificationFactory("SMS")
	emailFactory, _ := getNotificationFactory("Email")

	sendNotification(smsFactory)
	sendNotification(emailFactory)

	getMethod(smsFactory)
	getMethod(emailFactory)

	getChannel(smsFactory)
	getChannel(emailFactory)
}
