package subadminAuthorization

type LoginSubadminReqDto struct {
	Email    string `json:"email" bson:"email"`
	Password string `json:"password" bson:"password"`
}

type LoginSubadminResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
