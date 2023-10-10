package customers

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetCustomerResDto struct {
	Customer GetCustomersPaginationResDto `json:"data" bson:"data"`
	Status   bool                         `json:"status" bson:"status"`
	Message  string                       `json:"message" bson:"message"`
}

type GetCustomersPaginationResDto struct {
	Total       int                    `json:"total"`
	PerPage     int                    `json:"perPage"`
	CurrentPage int                    `json:"currentPage"`
	TotalPages  int                    `json:"totalPages"`
	Customers   []GetCustomersResponse `json:"customers"`
}

type (
	GetCustomersResponse struct {
		Id          primitive.ObjectID `json:"id" bson:"_id"`
		Name        string             `json:"name" bson:"name"`
		Email       string             `json:"email" bson:"email"`
		Image       string             `json:"image" bson:"image"`
		PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
		CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
		UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
		IsBlocked   bool               `json:"isBlocked" bson:"isBlocked"`
	}
	PhoneNumber struct {
		DialCode string `json:"dialCode" bson:"dialCode"`
		Number   string `json:"number" bson:"number"`
	}
)
