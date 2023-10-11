package adminAuth

type UpdateAdminReqDto struct {
	Name  string `json:"name" form:"name" bson:"name"`
	Email string `json:"email" form:"email" bson:"email"`
	Image string `json:"image" form:"image" bson:"image"`
}

type UpdateAdminResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
