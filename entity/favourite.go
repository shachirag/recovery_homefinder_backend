package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type FavouriteEntity struct {
	Id             primitive.ObjectID `json:"id" bson:"_id"`
	RecoveryHomeId primitive.ObjectID `json:"recoveryHomeId" bson:"recoveryHomeId"`
	UserId         primitive.ObjectID `json:"userId" bson:"userId"`
	CreatedAt      time.Time          `json:"createdAt" bson:"createdAt"`
}
