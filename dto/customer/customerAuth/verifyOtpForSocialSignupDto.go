package customerAuth

type SocialSignupVerifyOtpReqDto struct {
	Email      string `json:"email" bson:"email"`
	Name       string `json:"name" bson:"name"`
	EnteredOTP string `json:"otp" bson:"otp"`
}

type SocialSignupVerifyOtpResDto struct {
	Status   bool           `json:"status"`
	Message  string         `json:"message"`
	Token    string         `json:"token"`
	Customer CustomerResDto `json:"data"`
}
