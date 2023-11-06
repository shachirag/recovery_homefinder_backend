package dashboard

import (
	"context"
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/dashboard"
	dashboardHandler "recovery_homefinder_backend/dto/subadmin/dashboard"
	"recovery_homefinder_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary Count All
// @Description Count the number of documents in various collections
// @Tags dashboard in subadmin pannel
// @Accept application/json
//
// @Param Authorization header	string true	"Authentication header"
// @Param subadminId query string false "subadminId to fetch the recovery homes"
// @Produce json
// @Success 200 {object} dashboardHandler.GetAllCounts
// @Router /subadmin/total-counts [get]
func CountAll(c *fiber.Ctx) error {

	var (
		recoveryHomesColl = database.GetCollection("recoveryHomes")
	)

	subadminId := c.Query("subadminId", "")

	if subadminId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(dashboardHandler.GetAllCounts{
			Status:  false,
			Message: "subadminId is required",
		})
	}

	objID, err := primitive.ObjectIDFromHex(subadminId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dashboardHandler.GetAllCounts{
			Status:  false,
			Message: "Invalid subadmin ID",
		})
	}

	recoveryHomeFilter := bson.M{
		"isDeleted":    false,
		"createdBy.id": objID,
	}

	recoveryHomeCount, err1 := recoveryHomesColl.CountDocuments(ctx, recoveryHomeFilter)

	if err1 != nil {
		return c.Status(500).JSON(dashboardHandler.GetAllCounts{
			Status:  false,
			Message: "Error while counting documents",
		})
	}

	opts := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetLimit(10)
	cursor, err := recoveryHomesColl.Find(ctx, recoveryHomeFilter, opts)
	if err != nil {
		return c.Status(500).JSON(dashboardHandler.GetAllCounts{
			Status:  false,
			Message: "Error while fetching latest recovery homes",
		})
	}
	defer cursor.Close(ctx)

	// Create a slice to store the recovery home data for response
	var latestRecoveryHomesData []dashboardHandler.RecoveryHomeData

	// Iterate through the cursor and populate the response slice
	for cursor.Next(ctx) {
		var recoveryHome entity.RecoveryHomesEntity
		if err := cursor.Decode(&recoveryHome); err != nil {
			return c.Status(500).JSON(dashboard.GetAllCounts{
				Status:  false,
				Message: "Error while decoding latest recoveryHomes",
			})
		}

		// Append the recovery home data to the response slice
		latestRecoveryHomesData = append(latestRecoveryHomesData, dashboardHandler.RecoveryHomeData{
			Id:             recoveryHome.Id,
			GuestHouseName: recoveryHome.GuestHouseName,
			Location:       dashboardHandler.Location(recoveryHome.Location),
			TotalBeds:      recoveryHome.TotalBeds,
			BedsAvailable:  recoveryHome.BedsAvailable,
			Images:         []string{},
		})
		// Add the first image if it exists
		if len(recoveryHome.Images) > 0 {
			latestRecoveryHomesData[len(latestRecoveryHomesData)-1].Images = append(latestRecoveryHomesData[len(latestRecoveryHomesData)-1].Images, recoveryHome.Images[0])
		}
	}

	return c.Status(200).JSON(dashboardHandler.GetAllCounts{
		Status:              true,
		Message:             "Successfully counted documents in various collections.",
		RecoverHomeCount:    recoveryHomeCount,
		LatestRecoveryHomes: latestRecoveryHomesData,
	})
}
