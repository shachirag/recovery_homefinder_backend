package recoveryhomeHandlers

import (
	"recovery_homefinder_backend/database"
	recoveryHome "recovery_homefinder_backend/dto/customer/recoveryHome"
	"recovery_homefinder_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Get subadmin homes
// @Tags recovery homes in customer pannel
// @Description Get subadmin homes
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param subadminId query string false "subadmin ID"
// @Produce json
// @Success 200 {object} recoveryHome.SubadminRecoveryHomesResDto
// @Router /customer/subadmin-recovery-homes [get]
func GetSubadminHomes(c *fiber.Ctx) error {

	var (
		recoveryHomesColl = database.GetCollection("recoveryHomes")
	)

	idParam := c.Query("subadminId")

	if idParam == "" {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.SubadminRecoveryHomesResDto{
			Status:  false,
			Message: "subadmin id is mandatory",
		})
	}

	subadminID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.SubadminRecoveryHomesResDto{
			Status:  false,
			Message: "Invalid subadmin ID",
		})
	}

	filter := bson.M{
		"createdBy.id": subadminID,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	cursor, err := recoveryHomesColl.Find(ctx, filter, sortOptions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHome.SubadminRecoveryHomesResDto{
			Status:  false,
			Message: "Failed to fetch past booking data: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	var homesData []recoveryHome.SubadminRecoveryHomesResponse
	for cursor.Next(ctx) {
		var home entity.RecoveryHomesEntity
		if err := cursor.Decode(&home); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(recoveryHome.SubadminRecoveryHomesResDto{
				Status:  false,
				Message: "Failed to decode past bookings data: " + err.Error(),
			})
		}

		firstImage := ""
		if len(home.Images) > 0 {
			firstImage = home.Images[0]
		}

		homesData = append(homesData, recoveryHome.SubadminRecoveryHomesResponse{
			Id:             home.Id,
			GuestHouseName: home.GuestHouseName,
			Location:       recoveryHome.Location(home.Location),
			BedsAvailable:  home.BedsAvailable,
			TotalBeds:      home.TotalBeds,
			FirstImage:     firstImage,
		})
	}

	if len(homesData) == 0 {
		return c.Status(fiber.StatusOK).JSON(recoveryHome.SubadminRecoveryHomesResDto{
			Status:  false,
			Message: "No recoveryHomes data found.",
		})
	}

	return c.Status(fiber.StatusOK).JSON(recoveryHome.SubadminRecoveryHomesResDto{
		Status:        true,
		Message:       "Successfully fetched Past Bookings",
		RecoveryHomes: homesData,
	})
}
