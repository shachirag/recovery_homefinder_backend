package adminAuth

type ResendOtpReqDto struct {
	Email string `json:"email"`
}

type ResendOtpResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
