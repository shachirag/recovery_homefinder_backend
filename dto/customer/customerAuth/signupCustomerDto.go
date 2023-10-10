package customerAuth

type (
	AddCustomerReqDto struct {
		Name        string `json:"name" bson:"name"`
		Email       string `json:"email" bson:"email"`
		DialCode    string `json:"dialCode" bson:"dialCode"`
		PhoneNumber string `json:"phoneNumber" bson:"phoneNumber"`
		Password    string `json:"password" bson:"password"`
	}
	AddCustomerResDto struct {
		Status   bool           `json:"status"`
		Message  string         `json:"message"`
		Customer CustomerResDto `json:"data"`
		Token    string         `json:"token"`
	}
)
