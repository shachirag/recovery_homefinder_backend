package recoveryHome

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type RecoveryHomeResDto struct {
	Id                primitive.ObjectID `json:"id" bson:"_id"`
	GuestHouseName    string             `json:"guestHouseName" bson:"guestHouseName"`
	Location          Location           `json:"locationAddress" bson:"location"`
	PricePerBedWeekly float64            `json:"pricePerBedWeekly" bson:"pricePerBedWeekly"`
	EnrollmentFees    float64            `json:"enrollmentFees" bson:"enrollmentFees"`
	TotalBeds         int32              `json:"totalBeds" bson:"totalBeds"`
	BedsAvailable     int32              `json:"bedsAvailable" bson:"bedsAvailable"`
	AdditionalDetails string             `json:"additionalDetails" bson:"additionalDetails"`
	Description       string             `json:"description" bson:"description"`
	Images            []string           `json:"images" bson:"images"`
	IsLike            bool               `json:"isLike" bson:"isLike"`
}

type RecoveryHomeRes struct {
	RecoveryHome RecoveryHomeResDto `json:"data" bson:"data"`
	Status       bool               `json:"status" bson:"status"`
	Message      string             `json:"message" bson:"message"`
}
