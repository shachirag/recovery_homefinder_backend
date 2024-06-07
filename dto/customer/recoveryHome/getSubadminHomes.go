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
	Id             primitive.ObjectID `json:"id" bson:"_id"`
	GuestHouseName string             `json:"guestHouseName" bson:"guestHouseName"`
	Location       Location           `json:"locationAddress" bson:"location"`
	BedsAvailable  int32              `json:"bedsAvailable" bson:"bedsAvailable"`
	TotalBeds      int32              `json:"totalBeds" bson:"totalBeds"`
	FirstImage     string             `json:"firstImage,omitempty" bson:"-"`
}
