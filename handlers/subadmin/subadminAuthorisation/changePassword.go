package subadminAuth

import (
	"context"
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/subadmin/subadminAuthorization"
	"recovery_homefinder_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

var ctx = context.Background()

// @Summary Change subadmin Password
// @Description change subadmin Password
// @Tags subadmin authorization
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "subadmin ID"
// @Param subadmin body subadminAuthorization.ChangeSubadminPasswordReqDto true "Change password of subadmin"
// @Produce json
// @Success 200 {object} subadminAuthorization.ChangeSubadminPasswordResDto
// @Router /subadmin/change-password/{id} [put]
func ChangeSubadminPassword(c *fiber.Ctx) error {

	var (
		subadminColl = database.GetCollection("subadmin")
		data         subadminAuthorization.ChangeSubadminPasswordReqDto
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(subadminAuthorization.ChangeSubadminPasswordResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	// Get the subadmin ID from the request parameters
	subadminID := c.Params("id")

	// Convert the subadmin ID string to primitive.ObjectID
	objID, err := primitive.ObjectIDFromHex(subadminID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(subadminAuthorization.ChangeSubadminPasswordResDto{
			Status:  false,
			Message: "Invalid subadmin ID",
		})
	}

	// Find the subadmin document in MongoDB based on the provided admin ID
	filter := bson.M{"_id": objID}

	// Find the admin document in MongoDB
	result := subadminColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(subadminAuthorization.ChangeSubadminPasswordResDto{
				Status:  false,
				Message: "subadmin not found",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(subadminAuthorization.ChangeSubadminPasswordResDto{
			Status:  false,
			Message: "Error by finding subadmin " + err.Error(),
		})
	}

	// Decode the subadmin data
	var subadmin entity.SubadminEntity
	err = result.Decode(&subadmin)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(subadminAuthorization.ChangeSubadminPasswordResDto{
			Status:  false,
			Message: "Failed to decode subadmin data: " + err.Error(),
		})
	}

	// Check if the user is blocked
	if subadmin.IsBlocked {
		return c.Status(fiber.StatusForbidden).JSON(subadminAuthorization.ChangeSubadminPasswordResDto{
			Status:  false,
			Message: "You are blocked by the administrator",
		})
	}

	// Validate the current password
	err = bcrypt.CompareHashAndPassword([]byte(subadmin.Password), []byte(data.CurrentPassword))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(subadminAuthorization.ChangeSubadminPasswordResDto{
			Status:  false,
			Message: "Current password is incorrect",
		})
	}

	// Hash the new password
	hashedNewPassword, err := bcrypt.GenerateFromPassword([]byte(data.NewPassword), 6)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(subadminAuthorization.ChangeSubadminPasswordResDto{
			Status:  false,
			Message: "Failed to hash the new password",
		})
	}

	// Update the admin document with the new password
	update := bson.M{
		"$set": bson.M{
			"password": string(hashedNewPassword),
		},
	}

	// Execute the update operation
	updateRes, err := subadminColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(subadminAuthorization.ChangeSubadminPasswordResDto{
			Status:  false,
			Message: "Failed to update subadmin password in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(subadminAuthorization.ChangeSubadminPasswordResDto{
			Status:  false,
			Message: "subadmin not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(subadminAuthorization.ChangeSubadminPasswordResDto{
		Status:  true,
		Message: "subadmin password updated successfully",
	})
}
