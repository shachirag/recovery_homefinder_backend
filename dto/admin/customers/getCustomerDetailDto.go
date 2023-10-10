package customers

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type (
	GetCustomersResDto struct {
		Status   bool        `json:"status"`
		Message  string      `json:"message"`
		Customer CustomerRes `json:"data"`
	}
	CustomerRes struct {
		Id          primitive.ObjectID `json:"id" bson:"_id"`
		Name        string             `json:"name" bson:"name"`
		Email       string             `json:"email" bson:"email"`
		Image       string             `json:"image" bson:"image"`
		PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
		CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
		UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
		IsBlocked   bool               `json:"isBlocked" bson:"isBlocked"`
	}
)
