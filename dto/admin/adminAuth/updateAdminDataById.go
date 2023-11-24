package adminAuth

type UpdateAdminReqDto struct {
	Name     string `json:"name" form:"name" bson:"name"`
	Email    string `json:"email" form:"email" bson:"email"`
	Image    string `json:"image" form:"image" bson:"image"`
	Password string `json:"password" form:"password" bson:"password"`
}

type UpdateAdminResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Image   string `json:"image" bson:"image"`
}
