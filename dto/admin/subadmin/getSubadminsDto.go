package subadmins

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetSubadminResDto struct {
	Subadmin GetSubadminPaginationResDto `json:"data" bson:"data"`
	Status   bool                        `json:"status" bson:"status"`
	Message  string                      `json:"message" bson:"message"`
}

type GetSubadminPaginationResDto struct {
	Total       int                   `json:"total"`
	PerPage     int                   `json:"perPage"`
	CurrentPage int                   `json:"currentPage"`
	TotalPages  int                   `json:"totalPages"`
	Subadmins   []GetSubadminResponse `json:"subadmins"`
}

type (
	GetSubadminResponse struct {
		Id          primitive.ObjectID `json:"id" bson:"_id"`
		Name        string             `json:"name" bson:"name"`
		Email       string             `json:"email" bson:"email"`
		PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
		Image       string             `json:"image" bson:"image"`
		CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
		UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
		IsBlocked   bool               `json:"isBlocked" bson:"isBlocked"`
	}
	PhoneNumber struct {
		DialCode string `json:"dialCode" bson:"dialCode"`
		Number   string `json:"number" bson:"number"`
	}
)
