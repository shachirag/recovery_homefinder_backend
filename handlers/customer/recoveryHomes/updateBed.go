package recoveryhomeHandlers

import (
	"recovery_homefinder_backend/database"
	recoveryHome "recovery_homefinder_backend/dto/customer/recoveryHome"
	"recovery_homefinder_backend/entity"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Update bed
// @Description Update bed
// @Tags recovery homes in customer pannel
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "home ID"
// @Param home body recoveryHome.UpdateBedReqDto true "Update data of bed"
// @Produce json
// @Success 200 {object} recoveryHome.UpdateBedResDto
// @Router /customer/update-beds [put]
func UpdateBeds(c *fiber.Ctx) error {

	var (
		recoveryHomesColl = database.GetCollection("recoveryHomes")
		data              recoveryHome.UpdateBedReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(recoveryHome.UpdateBedResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	homeID := c.Params("id")
	if homeID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.UpdateBedResDto{
			Status:  false,
			Message: "home ID is missing in the request",
		})
	}

	objID, err := primitive.ObjectIDFromHex(homeID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.UpdateBedResDto{
			Status:  false,
			Message: "Invalid home ID",
		})
	}

	filter := bson.M{"_id": objID}

	var recoverHome entity.RecoveryHomesEntity
	err = recoveryHomesColl.FindOne(ctx, filter).Decode(&recoverHome)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHome.RecoveryHomeRes{
			Status:  false,
			Message: "Failed to fetch recover home data: " + err.Error(),
		})
	}

	if data.Beds > recoverHome.TotalBeds {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.RecoveryHomesResDto{
			Status:  false,
			Message: "Cannot exceed total beds",
		})
	}

	update := bson.M{
		"$set": bson.M{
			"bedsAvailable": data.Beds,
			"updatedAt":     time.Now().UTC(),
		},
	}

	updateRes, err := recoveryHomesColl.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHome.UpdateBedResDto{
			Status:  false,
			Message: "Failed to update home data in MongoDB: " + err.Error(),
		})
	}

	if updateRes.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(recoveryHome.UpdateBedResDto{
			Status:  false,
			Message: "home not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(recoveryHome.UpdateBedResDto{
		Status:  true,
		Message: "Beds updated successfully",
	})
}
