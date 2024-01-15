package recoveryHome

import (
	"recovery_homefinder_backend/dto/admin/customers"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type RecoveryHomeResDto struct {
	Id                          primitive.ObjectID `json:"id" bson:"_id"`
	GuestHouseName              string             `json:"guestHouseName" bson:"guestHouseName"`
	Location                    Location           `json:"locationAddress" bson:"location"`
	PricePerBedWeekly           float64            `json:"pricePerBedWeekly" bson:"pricePerBedWeekly"`
	EnrollmentFees              float64            `json:"enrollmentFees" bson:"enrollmentFees"`
	TotalBeds                   int32              `json:"totalBeds" bson:"totalBeds"`
	BedsAvailable               int32              `json:"bedsAvailable" bson:"bedsAvailable"`
	AdditionalDetails           []string           `json:"additionalDetails" bson:"additionalDetails"`
	Description                 string             `json:"description" bson:"description"`
	Images                      []string           `json:"images" bson:"images"`
	IsLike                      bool               `json:"isLike" bson:"isLike"`
	Level                       string             `json:"level" bson:"level"`
	MedicationAssistedTreatment string             `json:"medicationAssistedTreatment" bson:"medicationAssistedTreatment"`
	AdaComplaint                string             `json:"adaComplaint" bson:"adaComplaint"`
	Gender                      string             `json:"gender" bson:"gender"`
	PaymentType                 []string           `json:"paymentType" bson:"paymentType"`
	TransportOptions            []string           `json:"transportOptions" bson:"transportOptions"`
	NarrAccreditedOrCertified   string             `json:"narrAccreditedOrCertified" bson:"narrAccreditedOrCertified"`
	TypeOfStructure             string             `json:"typeOfStructure" bson:"typeOfStructure"`
	CreatedAt                   time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt                   time.Time          `json:"updatedAt" bson:"updatedAt"`
	ContactInfo                 ContactInfo        `json:"contactInfo" bson:"contactInfo"`
}

type ContactInfo struct {
	Name        string                `json:"name" bson:"name"`
	Email       string                `json:"email" bson:"email"`
	PhoneNumber customers.PhoneNumber `json:"phoneNumber" bson:"phoneNumber"`
	Url         string                `json:"url" bson:"url"`
	UpdatedAt   time.Time             `json:"updatedAt" bson:"updatedAt"`
}

type RecoveryHomeRes struct {
	RecoveryHome RecoveryHomeResDto `json:"data" bson:"data"`
	Status       bool               `json:"status" bson:"status"`
	Message      string             `json:"message" bson:"message"`
}
