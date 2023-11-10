package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SubadminEntity struct {
	Id          primitive.ObjectID `json:"id" bson:"_id"`
	Name        string             `json:"name" bson:"name"`
	Email       string             `json:"email" bson:"email"`
	Password    string             `json:"password" bson:"password"`
	PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
	Image       string             `json:"image" bson:"image"`
	CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
	IsBlocked   bool               `json:"isBlocked" bson:"isBlocked"`
	ContactInfo ContactInfo        `json:"contactInfo" bson:"contactInfo"`
}
