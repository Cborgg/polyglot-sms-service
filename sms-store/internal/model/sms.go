package model

import "time"

type SmsMessage struct {
	MessageID      string    `json:"messageId" bson:"message_id"`
	UserID         string    `json:"userId" bson:"user_id"`
	PhoneNumber    string    `json:"phoneNumber" bson:"phone_number"`
	Message        string    `json:"message" bson:"message"`
	Status         string    `json:"status" bson:"status"`
	Timestamp      int64     `json:"timestamp" bson:"timestamp"`
	VendorResponse string    `json:"vendorResponse" bson:"vendor_response"`
	CreatedAt      time.Time `json:"createdAt" bson:"created_at"`
}
