package recoveryHomes

type MiscDataResDto struct {
	Status  bool        `json:"status"`
	Message string      `json:"message"`
	Data    MiscDataRes `json:"data"`
}

type MiscDataRes struct {
	Level                 []string `json:"level"`
	Gender                []string `json:"gender"`
	TransportationOptions []string `json:"transportationOptions"`
	AdditionalDetails     []string `json:"additionalDetails"`
	TypeOfStructure       []string `json:"typeOfStructure"`
	PaymentTypes          []string `json:"paymentTypes"`
}
