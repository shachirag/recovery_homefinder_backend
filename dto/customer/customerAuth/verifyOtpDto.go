package customerAuth

type VerifyOtpReqDto struct {
	Email      string `json:"email" bson:"email"`
	EnteredOTP string `json:"otp" bson:"otp"`
}

type VerifyOtpResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
