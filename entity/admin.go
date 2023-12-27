package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AdminEntity struct {
	Id          primitive.ObjectID `json:"id" bson:"_id"`
	Name        string             `json:"name" bson:"name"`
	Email       string             `json:"email" bson:"email"`
	Password    string             `json:"password" bson:"password"`
	Image       string             `json:"image" bson:"image"`
	CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
	ContactInfo ContactInfo        `json:"contactInfo" bson:"contactInfo"`
}

type ContactInfo struct {
	Name        string      `json:"name" bson:"name"`
	Email       string      `json:"email" bson:"email"`
	PhoneNumber PhoneNumber `json:"phoneNumber" bson:"phoneNumber"`
	Url string `json:"url" bson:"url"`
	UpdatedAt   time.Time   `json:"updatedAt" bson:"updatedAt"`
}
