package adminAuth

type UpdateAdminReqDto struct {
	Name  string `json:"adminName" form:"adminName" bson:"name"`
	Image string `json:"image" form:"image" bson:"image"`
}

type UpdateAdminResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Image   string `json:"image" bson:"image"`
	Name    string `json:"name" bson:"name"`
}
