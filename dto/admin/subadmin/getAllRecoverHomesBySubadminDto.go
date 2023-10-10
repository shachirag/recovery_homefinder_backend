package subadmins

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetSubadminRecoveryHomesResDto struct {
	RecoveryHome GetSubadminRecoveryHomePaginationResDto `json:"data" bson:"data"`
	Status       bool                                    `json:"status" bson:"status"`
	Message      string                                  `json:"message" bson:"message"`
}

type GetSubadminRecoveryHomePaginationResDto struct {
	Total         int                                `json:"total"`
	PerPage       int                                `json:"perPage"`
	CurrentPage   int                                `json:"currentPage"`
	TotalPages    int                                `json:"totalPages"`
	RecoveryHomes []GetSubadminRecoveryHomesResponse `json:"recoveryHomes"`
}

type (
	GetSubadminRecoveryHomesResponse struct {
		Id             primitive.ObjectID `json:"id" bson:"_id"`
		GuestHouseName string             `json:"guestHouseName" bson:"guestHouseName"`
		Location       Location           `json:"locationAddress" bson:"location"`
		Images         []string           `json:"images" bson:"images"`
		TotalBeds      int32              `json:"totalBeds" bson:"totalBeds"`
		BedsAvailable  int32              `json:"bedsAvailable" bson:"bedsAvailable"`
		FirstImage     string             `json:"firstImage,omitempty" bson:"-"`
	}
	Location struct {
		Coordinates []float64 `json:"coordinates" bson:"coordinates"`
		Text        string    `json:"text" bson:"text"`
		Type        string    `json:"type" bson:"type"`
	}
)
