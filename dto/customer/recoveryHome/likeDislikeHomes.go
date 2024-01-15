package recoveryHome

type ChangeFavouriteStatusReq struct {
	IsLiked bool   `json:"isLiked" bson:"isLiked"`
	HomeId  string `json:"homeId" bson:"homeId"`
	UserId  string `json:"userId" bson:"userId"`
}

type ChangeFavouriteStatusRes struct {
	Status  bool   `json:"status" bson:"status"`
	Message string `json:"message" bson:"message"`
}
