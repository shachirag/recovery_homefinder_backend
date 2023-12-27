package contactInfos

import (
	"time"
)

type GetContactInfosResDto struct {
	Status      bool           `json:"status"`
	Message     string         `json:"message"`
	ContactInfo ContactInfoRes `json:"data"`
}

type ContactInfoRes struct {
	Name        string      `json:"name" bson:"name"`
	Email       string      `json:"email" bson:"email"`
	PhoneNumber PhoneNumber `json:"phoneNumber" bson:"phoneNumber"`
	Url string `json:"url" bson:"url"`
	UpdatedAt   time.Time   `json:"updatedAt" bson:"updatedAt"`
}

type PhoneNumber struct {
	DialCode string `json:"dialCode" bson:"dialCode"`
	Number   string `json:"number" bson:"number"`
}
