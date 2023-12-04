package handlers

import (
	"fmt"
	"recovery_homefinder_backend/entity"

	"recovery_homefinder_backend/database"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func SubadminBlockMiddleware(c *fiber.Ctx) error {
	isBlocked, statusCode, err := IsSubadminBlocked(c)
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

func IsSubadminBlocked(c *fiber.Ctx) (bool, int, error) {
	INVALID_TOKEN := "Invalid value in token, login again"
	// MUST_BE_USER := "Cannot login, must be customer"

	subadmin := c.Locals("user").(*jwt.Token)
	claims := subadmin.Claims.(jwt.MapClaims)

	sId := claims["Id"].(string)
	subadminId, err := primitive.ObjectIDFromHex(sId)
	if err != nil {
		return false, fiber.StatusUnprocessableEntity, fmt.Errorf(INVALID_TOKEN)
	}

	// role := claims["role"].(string)
	// if strings.ToLower(role) != "user" {
	// 	return false, fiber.StatusBadRequest, fmt.Errorf(MUST_BE_USER)
	// }
	fmt.Print(subadminId.Hex())
	subadminDoc := entity.SubadminEntity{}
	filter := bson.M{"_id": subadminId}
	err = database.GetCollection("subadmin").FindOne(ctx, filter).Decode(&subadminDoc)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return false, fiber.StatusNotFound, fmt.Errorf("No subadmin found ")
		}

		return false, fiber.StatusInternalServerError, fmt.Errorf("Error getting subadmin: %v\n", err.Error())
	}

	return subadminDoc.IsBlocked, fiber.StatusForbidden, nil
}
