package adminAuth

type LoginAdminReqDto struct {
	Email    string `json:"email" bson:"email"`
	Password string `json:"password" bson:"password"`
}

type LoginAdminResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
