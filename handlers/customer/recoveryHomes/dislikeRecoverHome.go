package recoveryhomeHandlers

import (
	"recovery_homefinder_backend/database"
	recoveryHome "recovery_homefinder_backend/dto/customer/recoveryHome"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @Summary dislike recovery home
// @Description dislike recovery home
// @Tags recovery homes in customer pannel
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param userId query string true "user ID"
// @Param homeId query string true "home ID"
// @Produce json
// @Success 200 {object} recoveryHome.ChangeFavouriteStatusRes
// @Router /customer/dislike-home [delete]
func DislikeHome(c *fiber.Ctx) error {

	var (
		favouriteColl = database.GetCollection("favourite")
	)

	userID := c.Query("userId")
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.ChangeFavouriteStatusRes{
			Status:  false,
			Message: "userID is missing in the request",
		})
	}

	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.ChangeFavouriteStatusRes{
			Status:  false,
			Message: "Invalid user ID",
		})
	}

	homeID := c.Query("homeId")
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.ChangeFavouriteStatusRes{
			Status:  false,
			Message: "userID is missing in the request",
		})
	}

	homeObjID, err := primitive.ObjectIDFromHex(homeID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.ChangeFavouriteStatusRes{
			Status:  false,
			Message: "Invalid home ID",
		})
	}

	filter := bson.M{"userId": userObjID, "recoveryHomeId": homeObjID}
	result := favouriteColl.FindOneAndDelete(ctx, filter)
	if result.Err() != nil {
		if result.Err() == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(recoveryHome.ChangeFavouriteStatusRes{
				Status:  false,
				Message: "home not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHome.ChangeFavouriteStatusRes{
			Status:  false,
			Message: "internal server error " + result.Err().Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(recoveryHome.ChangeFavouriteStatusRes{
		Status:  true,
		Message: "success",
	})
}
