package customerAuth

type (
	SocialCustomerReqDto struct {
		Email string `json:"email" bson:"email"`
	}
	SocialCustomerResponseDto struct {
		Status  bool   `json:"status"`
		Message string `json:"message"`
	}
)
