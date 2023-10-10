package contactInfos

type UpdateContactInfoReqDto struct {
	Name        string `json:"name" bson:"name"`
	Email       string `json:"email" bson:"email"`
	PhoneNumber string `json:"phoneNumber" bson:"phoneNumber"`
	DialCode    string `json:"dialCode" bson:"dialCode"`
}

type UpdateContactInfoResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
