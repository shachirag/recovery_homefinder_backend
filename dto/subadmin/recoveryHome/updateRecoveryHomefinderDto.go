package homeHandler

type UpdateRecoveryHomesReqDto struct {
	GuestHouseName              string   `json:"guestHouseName" form:"guestHouseName" bson:"guestHouseName"`
	Latitude                    string   `json:"latitude" form:"latitude" bson:"latitude"`
	Longitude                   string   `json:"longitude" form:"longitude" bson:"longitude"`
	Address                     string   `json:"address" form:"address" bson:"address"`
	PricePerBedWeekly           float64  `json:"pricePerBedWeekly" form:"pricePerBedWeekly" bson:"pricePerBedWeekly"`
	EnrollmentFees              float64  `json:"enrollmentFees" form:"enrollmentFees" bson:"enrollmentFees"`
	TotalBeds                   int32    `json:"totalBeds" form:"totalBeds" bson:"totalBeds"`
	BedsAvailable               int32    `json:"bedsAvailable" form:"bedsAvailable" bson:"bedsAvailable"`
	Level                       string   `json:"level" form:"level" bson:"level"`
	MedicationAssistedTreatment string   `json:"medicationAssistedTreatment" form:"medicationAssistedTreatment" bson:"medicationAssistedTreatment"`
	AdaComplaint                string   `json:"adaComplaint" form:"adaComplaint" bson:"adaComplaint"`
	Gender                      string   `json:"gender" form:"gender" bson:"gender"`
	PaymentType                 []string `json:"paymentType" form:"paymentType" bson:"paymentType"`
	TransportOptions            []string `json:"transportOptions" form:"transportOptions" bson:"transportOptions"`
	NarrAccreditedOrCertified   string   `json:"narrAccreditedOrCertified" form:"narrAccreditedOrCertified" bson:"narrAccreditedOrCertified"`
	AdditionalDetails           []string `json:"additionalDetails" form:"additionalDetails" bson:"additionalDetails"`
	TypeOfStructure             string   `json:"typeOfStructure" form:"typeOfStructure" bson:"typeOfStructure"`
	Description                 string   `json:"description" form:"description" bson:"description"`
	Images                      []string `json:"images" bson:"images"`
}

type UpdateRecoveryHomesResDto struct {
	Status  bool   `json:"status" bson:"status"`
	Message string `json:"message" bson:"message"`
}

type Location struct {
	Coordinates []float64 `json:"coordinates" bson:"coordinates"`
	Text        string    `json:"text" bson:"text"`
	Type        string    `json:"type" bson:"type"`
}
