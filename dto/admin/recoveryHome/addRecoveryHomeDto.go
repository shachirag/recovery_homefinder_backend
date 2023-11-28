package recoveryHomes

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type RecoveryHomesReqDto struct {
	GuestHouseName              string             `json:"guestHouseName" form:"guestHouseName" bson:"guestHouseName"`
	Latitude                    string             `json:"latitude" form:"latitude" bson:"latitude"`
	Longitude                   string             `json:"longitude" form:"longitude" bson:"longitude"`
	Address                     string             `json:"address" form:"address" bson:"address"`
	PricePerBedWeekly           float64            `json:"pricePerBedWeekly" form:"pricePerBedWeekly" bson:"pricePerBedWeekly"`
	EnrollmentFees              float64            `json:"enrollmentFees" form:"enrollmentFees" bson:"enrollmentFees"`
	TotalBeds                   int32              `json:"totalBeds" form:"totalBeds" bson:"totalBeds"`
	BedsAvailable               int32              `json:"bedsAvailable" form:"bedsAvailable" bson:"bedsAvailable"`
	Level                       string             `json:"level" form:"level" bson:"level"`
	MedicationAssistedTreatment string             `json:"medicationAssistedTreatment" form:"medicationAssistedTreatment" bson:"medicationAssistedTreatment"`
	AdaComplaint                string             `json:"adaComplaint" form:"adaComplaint" bson:"adaComplaint"`
	Gender                      string             `json:"gender" form:"gender" bson:"gender"`
	PaymentType                 []string             `json:"paymentType" form:"paymentType" bson:"paymentType"`
	TransportOptions            []string             `json:"transportOptions" form:"transportOptions" bson:"transportOptions"`
	NarrAccreditedOrCertified   string             `json:"narrAccreditedOrCertified" form:"narrAccreditedOrCertified" bson:"narrAccreditedOrCertified"`
	AdditionalDetails           []string             `json:"additionalDetails" form:"additionalDetails" bson:"additionalDetails"`
	TypeOfStructure             string             `json:"typeOfStructure" form:"typeOfStructure" bson:"typeOfStructure"`
	Description                 string             `json:"description" form:"description" bson:"description"`
	CreatedById                 primitive.ObjectID `json:"createdById" form:"createdById" bson:"createdById"`
}

type RecoveryHomesResDto struct {
	Status  bool   `json:"status" bson:"status"`
	Message string `json:"message" bson:"message"`
}
