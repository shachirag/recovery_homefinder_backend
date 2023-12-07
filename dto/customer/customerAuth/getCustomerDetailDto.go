package customerAuth

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetCustomerResDto struct {
	Status   bool          `json:"status"`
	Message  string        `json:"message"`
	Customer *CustomerData `json:"data"`
}

type CustomerData struct {
	Id          primitive.ObjectID `json:"id" bson:"_id"`
	Name        string             `json:"name" bson:"name"`
	Email       string             `json:"email" bson:"email"`
	Image       string             `json:"image" bson:"image"`
	PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
	Password    string             `json:"password" bson:"password"`
	CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
	HasPassword bool               `json:"hasPassword" bson:"hasPassword"`
}
