package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type (
	CustomerEntity struct {
		Id          primitive.ObjectID `json:"_id" bson:"_id"`
		Name        string             `json:"name" bson:"name"`
		Email       string             `json:"email" bson:"email"`
		Password    string             `json:"password" bson:"password"`
		Image       string             `json:"image" bson:"image"`
		CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
		UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
		PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
		IsBlocked   bool               `bson:"isBlocked" json:"isBlocked"`
		IsDeleted   bool               `bson:"isDeleted" json:"isDeleted"`
		GoogleId    string             `bson:"googleId" json:"googleId"`
		AppleId     string             `bson:"appleId" json:"appleId"`
	}
	PhoneNumber struct {
		DialCode string `json:"dialCode" bson:"dialCode"`
		Number   string `json:"number" bson:"number"`
	}
)
