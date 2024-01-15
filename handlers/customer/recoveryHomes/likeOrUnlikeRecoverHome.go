package recoveryhomeHandlers

import (
	"recovery_homefinder_backend/database"
	recoveryHome "recovery_homefinder_backend/dto/customer/recoveryHome"
	"recovery_homefinder_backend/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary like dislike recover home
// @Tags recovery homes in customer pannel
// @Description like dislike recover home
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param recoveryHomes formData   recoveryHome.ChangeFavouriteStatusReq true "add details of recovery Homes"
// @Param images formData file false "recovery home images"
// @Produce json
// @Success 200 {object} recoveryHome.ChangeFavouriteStatusRes
// @Router /customer/add-favourite [post]
func LikeOrUnlikeRecoveryHome(c *fiber.Ctx) error {
	var (
		favouriteColl = database.GetCollection("favourite")
		data          recoveryHome.ChangeFavouriteStatusReq
		favourite     entity.FavouriteEntity
	)

	// Parsing the request body
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHome.ChangeFavouriteStatusRes{
			Status:  false,
			Message: err.Error(),
		})
	}

	// Find the customer document in MongoDB based on the provided customer ID
	homeObjID, err := primitive.ObjectIDFromHex(data.HomeId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.ChangeFavouriteStatusRes{
			Status:  false,
			Message: "Invalid customer ID",
		})
	}

	// Find the customer document in MongoDB based on the provided customer ID
	userObjID, err := primitive.ObjectIDFromHex(data.UserId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.ChangeFavouriteStatusRes{
			Status:  false,
			Message: "Invalid customer ID",
		})
	}

	favourite = entity.FavouriteEntity{
		Id:             primitive.NewObjectID(),
		RecoveryHomeId: homeObjID,
		UserId:         userObjID,
		CreatedAt:      time.Now().UTC(),
	}

	_, err = favouriteColl.InsertOne(ctx, favourite)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHome.ChangeFavouriteStatusRes{
			Status:  false,
			Message: "Failed to insert favourite data into MongoDB: " + err.Error(),
		})
	}

	recoveryHomeRes := recoveryHome.ChangeFavouriteStatusRes{
		Status:  true,
		Message: "success",
	}
	return c.Status(fiber.StatusOK).JSON(recoveryHomeRes)
}
