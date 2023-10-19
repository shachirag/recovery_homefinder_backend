package adminAuth

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type LoginVerifyOtpReqDto struct {
	Email      string `json:"email" bson:"email"`
	Password   string `json:"password" bson:"password"`
	EnteredOTP string `json:"otp" bson:"otp"`
}

type LoginVerifyOtpResDto struct {
	Status  bool        `json:"status"`
	Message string      `json:"message"`
	Admin   GetAdminRes `json:"data"`
	Token   string      `json:"token"`
}

type GetAdminRes struct {
	Id        primitive.ObjectID `json:"id" bson:"_id"`
	Name      string             `json:"name" bson:"name"`
	Email     string             `json:"email" bson:"email"`
	Image     string             `json:"image" bson:"image"`
	CreatedAt time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt time.Time          `json:"updatedAt" bson:"updatedAt"`
}
