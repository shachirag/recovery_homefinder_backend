package handlers

import (
	"context"
	"fmt"
	"recovery_homefinder_backend/entity"
	"strings"

	"recovery_homefinder_backend/database"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var ctx = context.Background()

type ResponseDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

func UserBlockMiddleware(c *fiber.Ctx) error {
	isBlocked, statusCode, err := IsUserBlocked(c)
	if err != nil {
		return c.Status(statusCode).JSON(ResponseDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	if isBlocked {
		return c.Status(statusCode).JSON(ResponseDto{
			Status:  false,
			Message: "you are blocked by the administrator",
		})
	}

	return c.Next()
}

func IsUserBlocked(c *fiber.Ctx) (bool, int, error) {
	INVALID_TOKEN := "Invalid value in token, login again"

	customer := c.Locals("user").(*jwt.Token)
	claims := customer.Claims.(jwt.MapClaims)

	uId := claims["Id"].(string)
	userId, err := primitive.ObjectIDFromHex(uId)
	if err != nil {
		return false, fiber.StatusUnprocessableEntity, fmt.Errorf(INVALID_TOKEN)
	}

	role := claims["role"].(string)
	if strings.ToLower(role) == "user" {
		// Fetch the customer
		customerDoc := entity.CustomerEntity{}
		filter := bson.M{"_id": userId}
		err = database.GetCollection("customers").FindOne(ctx, filter).Decode(&customerDoc)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return false, fiber.StatusNotFound, fmt.Errorf("no customer found")
			}
			return false, fiber.StatusInternalServerError, fmt.Errorf("Error getting customer: %v\n", err.Error())
		}

		// User is blocked if the status is true
		return customerDoc.IsBlocked, fiber.StatusForbidden, nil
	} else if strings.ToLower(role) == "subadmin" {
		// Fetch the subadmin
		subadminDoc := entity.SubadminEntity{}
		filter := bson.M{"_id": userId}
		err = database.GetCollection("subadmin").FindOne(ctx, filter).Decode(&subadminDoc)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return false, fiber.StatusNotFound, fmt.Errorf("no subadmin found")
			}
			return false, fiber.StatusInternalServerError, fmt.Errorf("Error getting subadmin: %v\n", err.Error())
		}

		// Check if the subadmin is blocked
		return subadminDoc.IsBlocked, fiber.StatusForbidden, nil
	}

	// For 'admin' role, continue without any block checks
	return false, 0, nil
}
