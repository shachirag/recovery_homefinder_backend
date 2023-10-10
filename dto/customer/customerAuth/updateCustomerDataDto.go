package customerAuth

type UpdateCustomerReqDto struct {
	Name        string `json:"name" form:"name" bson:"name"`
	Email       string `json:"email" form:"email" bson:"email"`
	DialCode    string `json:"dialCode" form:"dialCode" bson:"dialCode"`
	PhoneNumber string `json:"phoneNumber" form:"phoneNumber" bson:"phoneNumber"`
}

type UpdateCustomerResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
