package adminAuth

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type LoginAdminReqDto struct {
	Email    string `json:"email" bson:"email"`
	Password string `json:"password" bson:"password"`
}

type (
	LoginAdminResDto struct {
		Status  bool        `json:"status"`
		Message string      `json:"message"`
		Admin   AdminResDto `json:"admin"`
		Token   string      `json:"token"`
	}
	AdminResDto struct {
		Id        primitive.ObjectID `json:"id" bson:"_id"`
		Name      string             `json:"name" bson:"name"`
		Email     string             `json:"email" bson:"email"`
		Image     string             `json:"image" bson:"image"`
		CreatedAt time.Time          `json:"createdAt" bson:"createdAt"`
		UpdatedAt time.Time          `json:"updatedAt" bson:"updatedAt"`
	}
)
