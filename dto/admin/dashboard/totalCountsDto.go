package dashboard

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetAllCounts struct {
	Status           bool           `json:"status"`
	Message          string         `json:"message"`
	CustomerCount    int64          `json:"customerCount"`
	RecoverHomeCount int64          `json:"recoverHomeCount"`
	SubadminCount    int64          `json:"subadminCount"`
	LatestCustomers  []CustomerData `json:"latestCustomers"`
}

type CustomerData struct {
	Id          primitive.ObjectID `json:"id" bson:"_id"`
	Name        string             `json:"name" bson:"name"`
	Email       string             `json:"email" bson:"email"`
	Password    string             `json:"password" bson:"password"`
	Image       string             `json:"image" bson:"image"`
	CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
	PhoneNumber PhoneNumber        `json:"phoneNumber" bson:"phoneNumber"`
}

type PhoneNumber struct {
	DialCode string `json:"dialCode" bson:"dialCode"`
	Number   string `json:"number" bson:"number"`
}
