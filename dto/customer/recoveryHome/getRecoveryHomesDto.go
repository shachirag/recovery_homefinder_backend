package recoveryHome

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type RecoveryHomesResDto struct {
	RecoveryHome RecoveryHomePaginationResDto `json:"data" bson:"data"`
	Status       bool                         `json:"status" bson:"status"`
	Message      string                       `json:"message" bson:"message"`
}

type RecoveryHomePaginationResDto struct {
	Total         int                     `json:"total"`
	PerPage       int                     `json:"perPage"`
	CurrentPage   int                     `json:"currentPage"`
	TotalPages    int                     `json:"totalPages"`
	RecoveryHomes []RecoveryHomesResponse `json:"recoveryHomes"`
}

type (
	RecoveryHomesResponse struct {
		Id                primitive.ObjectID `json:"id" bson:"_id"`
		GuestHouseName    string             `json:"guestHouseName" bson:"guestHouseName"`
		Location          Location           `json:"locationAddress" bson:"location"`
		Images            []string           `json:"images" bson:"images"`
		PricePerBedWeekly float64            `json:"pricePerBedWeekly" bson:"pricePerBedWeekly"`
		BedsAvailable     int32              `json:"bedsAvailable" bson:"bedsAvailable"`
		FirstImage        string             `json:"firstImage,omitempty" bson:"-"`
		IsLike            bool               `json:"isLike" bson:"isLike"`
	}
	Location struct {
		Coordinates []float64 `json:"coordinates" bson:"coordinates"`
		Text        string    `json:"text" bson:"text"`
		Type        string    `json:"type" bson:"type"`
	}
)

type RecoveryHomesResponseDto struct {
	RecoveryHome []RecoveryHomePaginationResponseDto `json:"data" bson:"data"`
	Status       bool                                `json:"status" bson:"status"`
	Message      string                              `json:"message" bson:"message"`
}

type RecoveryHomePaginationResponseDto struct {
	Id                primitive.ObjectID `json:"id" bson:"_id"`
	GuestHouseName    string             `json:"guestHouseName" bson:"guestHouseName"`
	Location          Location           `json:"locationAddress" bson:"location"`
	Images            []string           `json:"images" bson:"images"`
	PricePerBedWeekly float64            `json:"pricePerBedWeekly" bson:"pricePerBedWeekly"`
	BedsAvailable     int32              `json:"bedsAvailable" bson:"bedsAvailable"`
	FirstImage        string             `json:"firstImage,omitempty" bson:"-"`
	IsLike            bool               `json:"isLike" bson:"isLike"`
}
