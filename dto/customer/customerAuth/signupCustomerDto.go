package customerAuth

type (
	CustomerReqDto struct {
		Email       string `json:"email" bson:"email"`
		DialCode    string `json:"dialCode" bson:"dialCode"`
		PhoneNumber string `json:"phoneNumber" bson:"phoneNumber"`
	}
	CustomerResponseDto struct {
		Status  bool   `json:"status"`
		Message string `json:"message"`
	}
)
