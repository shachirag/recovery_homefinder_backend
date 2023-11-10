package handlers

import (
	"context"
	"errors"
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/entity"

	jtoken "github.com/golang-jwt/jwt/v4"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func IsUserBlocked(c *fiber.Ctx) (bool, error) {

	var (
		customer     entity.CustomerEntity
		customerColl = database.GetCollection("customers")
	)

	jwtUser := c.Locals("customer").(*jtoken.Token)
	claims := jwtUser.Claims.(jtoken.MapClaims)
	uid := claims["Id"].(string)

	// Parse the user id to object id
	userId, err := primitive.ObjectIDFromHex(uid)
	if err != nil {
		// Handle invalid user ID format
		return false, errors.New("invalid user ID format")
	}

	// Fetch the user
	filter := bson.M{"_id": userId}
	err = customerColl.FindOne(context.TODO(), filter).Decode(&customer)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			// User not found
			return false, errors.New("user not found")
		}
		return false, err
	}

	// Check if the user is blocked
	return customer.IsBlocked, nil
}
