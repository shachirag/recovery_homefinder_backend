package subadminAuthorization

type UpdateSubadminReqDto struct {
	Name  string `json:"subadminName" form:"subadminName" bson:"name"`
	Image string `json:"image" form:"image" bson:"image"`
}

type UpdateSubadminResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Image   string `json:"image"`
	Name    string `json:"name" bson:"name"`
}
