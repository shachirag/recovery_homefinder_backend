package subadminAuthorization

type UpdateSubadminReqDto struct {
	Name  string `json:"name" form:"name" bson:"name"`
	Email string `json:"email" form:"email" bson:"email"`
	Image string `json:"image" form:"image" bson:"image"`
}

type UpdateSubadminResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Image   string `json:"image"`
}
