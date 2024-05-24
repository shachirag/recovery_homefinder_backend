package recoveryHome

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SubadminRecoveryHomesResDto struct {
	RecoveryHomes []SubadminRecoveryHomesResponse `json:"data" bson:"data"`
	Status        bool                            `json:"status" bson:"status"`
	Message       string                          `json:"message" bson:"message"`
}

type SubadminRecoveryHomesResponse struct {
	Id                primitive.ObjectID `json:"id" bson:"_id"`
	GuestHouseName    string             `json:"guestHouseName" bson:"guestHouseName"`
	Location          Location           `json:"locationAddress" bson:"location"`
	PricePerBedWeekly float64            `json:"pricePerBedWeekly" bson:"pricePerBedWeekly"`
	BedsAvailable     int32              `json:"bedsAvailable" bson:"bedsAvailable"`
	FirstImage        string             `json:"firstImage,omitempty" bson:"-"`
	IsLike            bool               `json:"isLike" bson:"isLike"`
}
