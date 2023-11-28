package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type (
	RecoveryHomesEntity struct {
		Id                          primitive.ObjectID `json:"id" bson:"_id"`
		GuestHouseName              string             `json:"guestHouseName" bson:"guestHouseName"`
		Location                    Location           `json:"locationAddress" bson:"location"`
		PricePerBedWeekly           float64            `json:"pricePerBedWeekly" bson:"pricePerBedWeekly"`
		EnrollmentFees              float64            `json:"enrollmentFees" bson:"enrollmentFees"`
		TotalBeds                   int32              `json:"totalBeds" bson:"totalBeds"`
		BedsAvailable               int32              `json:"bedsAvailable" bson:"bedsAvailable"`
		Level                       string             `json:"level" bson:"level"`
		MedicationAssistedTreatment string             `json:"medicationAssistedTreatment" bson:"medicationAssistedTreatment"`
		AdaComplaint                string             `json:"adaComplaint" bson:"adaComplaint"`
		Gender                      string             `json:"gender" bson:"gender"`
		PaymentType                 []string           `json:"paymentType" bson:"paymentType"`
		TransportOptions            []string           `json:"transportOptions" bson:"transportOptions"`
		NarrAccreditedOrCertified   string             `json:"narrAccreditedOrCertified" bson:"narrAccreditedOrCertified"`
		AdditionalDetails           []string           `json:"additionalDetails" bson:"additionalDetails"`
		TypeOfStructure             string             `json:"typeOfStructure" bson:"typeOfStructure"`
		Description                 string             `json:"description" bson:"description"`
		IsDeleted                   bool               `json:"isDeleted" bson:"isDeleted"`
		Images                      []string           `json:"images" bson:"images"`
		CreatedAt                   time.Time          `json:"createdAt" bson:"createdAt"`
		UpdatedAt                   time.Time          `json:"updatedAt" bson:"updatedAt"`
		CreatedBy                   CreatedBy          `json:"createdBy" bson:"createdBy"`
		IsLike                      bool               `json:"isLike" bson:"isLike"`
	}
	Location struct {
		Coordinates []float64 `json:"coordinates" bson:"coordinates"`
		Text        string    `json:"text" bson:"text"`
		Type        string    `json:"type" bson:"type"`
	}
	CreatedBy struct {
		Id          primitive.ObjectID `json:"id" bson:"id"`
		Type        string             `json:"type" bson:"type"`
		ContactInfo ContactInfo        `json:"contactInfo" bson:"contactInfo"`
	}
)
