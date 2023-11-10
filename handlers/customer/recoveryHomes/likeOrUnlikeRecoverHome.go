package recoveryhomeHandlers

import (
	"recovery_homefinder_backend/database"
	recoveryHome "recovery_homefinder_backend/dto/customer/recoveryHome"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary like or unlike recovery home
// @Tags recovery homes in customer pannel
// @Description like or unlike recovery home
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "recovery home ID"
// @Param isLike query bool false "IsLike value (true or false)"
// @Produce json
// @Success 200 {object} recoveryHome.LikeUnlikeRecoveryHomeResDto
// @Router /customer/like-unlike-recovery-home/{id} [put]
func LikeOrUnlikeRecoveryHome(c *fiber.Ctx) error {

	// isBlocked, err := handlers.IsUserBlocked(c)
	// if err != nil {
	// 	return c.Status(fiber.StatusInternalServerError).JSON(recoveryHome.LikeUnlikeRecoveryHomeResDto{
	// 		Status:  false,
	// 		Message: err.Error(),
	// 	})
	// }

	// // Check if the user is blocked
	// if isBlocked {
	// 	return c.Status(fiber.StatusForbidden).JSON(recoveryHome.LikeUnlikeRecoveryHomeResDto{
	// 		Status:  false,
	// 		Message: "User is blocked",
	// 	})
	// }

	recoveryHomeID := c.Params("id")
	objId, err := primitive.ObjectIDFromHex(recoveryHomeID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.LikeUnlikeRecoveryHomeResDto{
			Status:  false,
			Message: "failed to convert id to objectId: " + err.Error(),
		})
	}

	// Parse the isLike query parameter as a boolean
	isLikeParam := c.Query("isLike")
	isLike, err := strconv.ParseBool(isLikeParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.LikeUnlikeRecoveryHomeResDto{
			Status:  false,
			Message: "Invalid value for isLike: " + err.Error(),
		})
	}

	recoveryHomesColl := database.GetCollection("recoveryHomes")

	// Create a filter to find the recovery home by ID
	filter := bson.M{"_id": objId}

	// Create an update to set the isDeleted field
	update := bson.M{"$set": bson.M{"isLike": isLike}}

	// Update the additional Item isDeleted field
	result, err := recoveryHomesColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHome.LikeUnlikeRecoveryHomeResDto{
			Status:  false,
			Message: "Failed to update recovery home status: " + err.Error(),
		})
	}

	if result.ModifiedCount == 0 {
		// No documents were modified
		return c.Status(fiber.StatusOK).JSON(recoveryHome.LikeUnlikeRecoveryHomeResDto{
			Status:  false,
			Message: "No documents were modified",
		})
	}

	response := recoveryHome.LikeUnlikeRecoveryHomeResDto{
		Status:  true,
		Message: "recovery home status updated successfully",
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
