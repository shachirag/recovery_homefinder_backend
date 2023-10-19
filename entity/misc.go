package entity

type MiscEntity struct {
	Id                    string   `json:"id" bson:"_id"`
	Level                 []string `json:"level" bson:"level"`
	Gender                []string `json:"gender" bson:"gender"`
	TransportationOptions []string `json:"transportationOptions" bson:"transportationOptions"`
	AdditionalDetails     []string `json:"additionalDetails" bson:"additionalDetails"`
	TypeOfStructure       []string `json:"typeOfStructure" bson:"typeOfStructure"`
	PaymentTypes          []string `json:"paymentTypes" bson:"paymentTypes"`
}
