package dashboardHandler

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetAllCounts struct {
	Status              bool               `json:"status"`
	Message             string             `json:"message"`
	RecoverHomeCount    int64              `json:"recoverHomeCount"`
	LatestRecoveryHomes []RecoveryHomeData `json:"latestRecoveryHomes"`
}

type RecoveryHomeData struct {
	Id             primitive.ObjectID `json:"id" bson:"_id"`
	GuestHouseName string             `json:"guestHouseName" bson:"guestHouseName"`
	Location       Location           `json:"locationAddress" bson:"location"`
	Images         []string           `json:"images" bson:"images"`
	TotalBeds      int32              `json:"totalBeds" bson:"totalBeds"`
	BedsAvailable  int32              `json:"bedsAvailable" bson:"bedsAvailable"`
}

type PhoneNumber struct {
	DialCode string `json:"dialCode" bson:"dialCode"`
	Number   string `json:"number" bson:"number"`
}

type Location struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Text        string    `json:"text" bson:"text"`
	Type        string    `json:"type" bson:"type"`
}
