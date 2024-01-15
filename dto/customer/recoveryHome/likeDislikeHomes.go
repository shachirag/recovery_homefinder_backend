package recoveryHome

type ChangeFavouriteStatusReq struct {
	HomeId string `json:"homeId" bson:"homeId"`
	UserId string `json:"userId" bson:"userId"`
}

type ChangeFavouriteStatusRes struct {
	Status  bool   `json:"status" bson:"status"`
	Message string `json:"message" bson:"message"`
}
