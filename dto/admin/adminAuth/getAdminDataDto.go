package adminAuth

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type (
	GetAdminResDto struct {
		Status  bool     `json:"status"`
		Message string   `json:"message"`
		Admin   AdminRes `json:"admin"`
	}
	AdminRes struct {
		Id        primitive.ObjectID `json:"id" bson:"_id"`
		Name      string             `json:"name" bson:"name"`
		Email     string             `json:"email" bson:"email"`
		Image     string             `json:"image" bson:"image"`
		Password  string             `json:"password" bson:"password"`
		CreatedAt time.Time          `json:"createdAt" bson:"createdAt"`
		UpdatedAt time.Time          `json:"updatedAt" bson:"updatedAt"`
	}
)
