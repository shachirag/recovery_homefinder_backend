package contactInfos

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetContactInfosResDto struct {
	Status      bool           `json:"status"`
	Message     string         `json:"message"`
	ContactInfo ContactInfoRes `json:"data"`
}

type ContactInfoRes struct {
	Id          primitive.ObjectID `json:"id" bson:"_id"`
	Name        string             `json:"name" bson:"name"`
	Email       string             `json:"email" bson:"email"`
	PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
	CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
}

type PhoneNumber struct {
	DialCode string `json:"dialCode" bson:"dialCode"`
	Number   string `json:"number" bson:"number"`
}
