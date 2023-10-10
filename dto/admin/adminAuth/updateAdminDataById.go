package adminAuth

type UpdateAdminReqDto struct {
	FirstName string `json:"firstName" form:"firstName" bson:"firstName"`
	LastName  string `json:"lastName" form:"lastName" bson:"lastName"`
	Email     string `json:"email" form:"email" bson:"email"`
	Password  string `json:"password" form:"password" bson:"password"`
}

type UpdateAdminResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
