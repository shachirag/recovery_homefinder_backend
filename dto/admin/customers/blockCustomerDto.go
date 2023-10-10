package customers

type UpdateUserStatusResDto struct {
	Status   bool                         `json:"status" bson:"status"`
	Message  string                       `json:"message" bson:"message"`
}