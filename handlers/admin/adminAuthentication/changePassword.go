package adminAuthentication

import (
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/adminAuth"
	"recovery_homefinder_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

// @Summary Change Admin Password
// @Description change Admin Password
// @Tags admin authorization
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "Admin ID"
// @Param admin body adminAuth.ChangeAdminPasswordReqDto true "Change password of admin"
// @Produce json
// @Success 200 {object} adminAuth.ChangeAdminPasswordResDto
// @Router /admin/change-password/{id} [put]
func ChangeAdminPassword(c *fiber.Ctx) error {
	var (
		adminColl = database.GetCollection("admin")
		data      adminAuth.ChangeAdminPasswordReqDto
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	// Get the admin ID from the request parameters
	adminID := c.Params("id")

	// Convert the admin ID string to primitive.ObjectID
	objID, err := primitive.ObjectIDFromHex(adminID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Invalid admin ID",
		})
	}

	// Find the admin document in MongoDB based on the provided admin ID
	filter := bson.M{"_id": objID}

	// Find the admin document in MongoDB
	result := adminColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(adminAuth.ChangeAdminPasswordResDto{
				Status:  false,
				Message: "Admin not found",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Error by finding admin " + err.Error(),
		})
	}

	// Decode the admin data
	var admin entity.AdminEntity
	err = result.Decode(&admin)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Failed to decode admin data: " + err.Error(),
		})
	}

	// Validate the current password
	err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(data.CurrentPassword))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Current password is incorrect",
		})
	}

	// Hash the new password
	hashedNewPassword, err := bcrypt.GenerateFromPassword([]byte(data.NewPassword), 6)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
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
	updateRes, err := adminColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Failed to update admin password in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(adminAuth.ChangeAdminPasswordResDto{
			Status:  false,
			Message: "Admin not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(adminAuth.ChangeAdminPasswordResDto{
		Status:  true,
		Message: "Admin password updated successfully",
	})
}
