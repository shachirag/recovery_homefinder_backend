package customerAuth

type SocialLoginCustomerReqDto struct {
	Email string `json:"email" bson:"email"`
}

type SocialLoginCustomerResDto struct {
	Status   bool            `json:"status"`
	Message  string          `json:"message"`
	Customer *CustomerResDto `json:"data"`
	Token    string          `json:"token"`
}
