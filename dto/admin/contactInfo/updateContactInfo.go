package contactInfos

type UpdateContactInfoReqDto struct {
	Name        string `json:"name" bson:"name"`
	Email       string `json:"email" bson:"email"`
	PhoneNumber string `json:"phoneNumber" bson:"phoneNumber"`
	Url string `json:"url" bson:"url"`
	DialCode    string `json:"dialCode" bson:"dialCode"`
}

type UpdateContactInfoResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
