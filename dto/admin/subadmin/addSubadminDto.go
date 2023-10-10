package subadmins

type AddSubadminReqDto struct {
	Name        string `json:"name" form:"name" bson:"name"`
	Email       string `json:"email" form:"email" bson:"email"`
	DialCode    string `json:"dialCode" form:"dialCode" bson:"dialCode"`
	PhoneNumber string `json:"phoneNumber" form:"phoneNumber" bson:"phoneNumber"`
	Password    string `json:"password" password:"password" bson:"password"`
}

type AddSubadminResDto struct {
	Status  bool   `json:"status" bson:"status"`
	Message string `json:"message" bson:"message"`
}
