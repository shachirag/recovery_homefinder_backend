package recoveryHome

type LikeUnlikeRecoveryHomeResDto struct {
	Status  bool   `json:"status" bson:"status"`
	Message string `json:"message" bson:"message"`
}
