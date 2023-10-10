package recoveryHomesHandlers

import (
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/recoveryHome"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary delete recovery home
// @Tags recovery homes in admin pannel
// @Description delete recovery home
// @Accept json
//	@Param Authorization header	string true	"Authentication header"
// @Param id path string true "recovery home ID"
// @Param isDeleted query bool false "IsDeleted value (true or false)"
// @Produce json
// @Success 200 {object} recoveryHomes.DeletedRecoveryHomeResDto
// @Router /admin/delete-recovery-home/{id} [put]
func DeletedRecoveryHome(c *fiber.Ctx) error {
	recoveryHomeID := c.Params("id")
	objId, err := primitive.ObjectIDFromHex(recoveryHomeID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHomes.DeletedRecoveryHomeResDto{
			Status:  false,
			Message: "failed to convert id to objectId: " + err.Error(),
		})
	}

	// Parse the isDeleted query parameter as a boolean
	isDeletedParam := c.Query("isDeleted")
	isDeleted, err := strconv.ParseBool(isDeletedParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHomes.DeletedRecoveryHomeResDto{
			Status:  false,
			Message: "Invalid value for isDeleted: " + err.Error(),
		})
	}

	recoveryHomesColl := database.GetCollection("recoveryHomes")

	// Create a filter to find the recovery home by ID
	filter := bson.M{"_id": objId}

	// Create an update to set the isDeleted field
	update := bson.M{"$set": bson.M{"isDeleted": isDeleted}}

	// Update the additional Item isDeleted field
	result, err := recoveryHomesColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.DeletedRecoveryHomeResDto{
			Status:  false,
			Message: "Failed to delete recovery home: " + err.Error(),
		})
	}

	if result.ModifiedCount == 0 {
		// No documents were modified
		return c.Status(fiber.StatusOK).JSON(recoveryHomes.DeletedRecoveryHomeResDto{
			Status:  false,
			Message: "No documents were modified",
		})
	}

	response := recoveryHomes.DeletedRecoveryHomeResDto{
		Status:  true,
		Message: "deleted successfully",
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
