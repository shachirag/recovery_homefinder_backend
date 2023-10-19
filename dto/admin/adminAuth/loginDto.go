package adminAuth

type LoginAdminReqDto struct {
	Email string `json:"email" bson:"email"`
}

type LoginAdminResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
