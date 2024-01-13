package dashboardHandlers

import (
	"context"
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/dashboard"
	"recovery_homefinder_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary Count All
// @Description Count the number of documents in various collections
// @Tags dashboard in admin pannel
// @Accept application/json
//
// @Param Authorization header	string true	"Authentication header"
// @Param adminId query string true "Search recovery homes by adminId"
// @Produce json
// @Success 200 {object} dashboard.GetAllCounts
// @Router /admin/total-counts [get]
func CountAll(c *fiber.Ctx) error {

	var (
		recoveryHomesColl = database.GetCollection("recoveryHomes")
		customersColl     = database.GetCollection("customers")
		subadminColl      = database.GetCollection("subadmin")
	)

	adminID := c.Query("adminId")
	// Check if the subadminId parameter is provided
	if adminID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(dashboard.GetAllCounts{
			Status:  false,
			Message: "adminId parameter is required",
		})
	}

	objadminID, err := primitive.ObjectIDFromHex(adminID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dashboard.GetAllCounts{
			Status:  false,
			Message: "Failed to convert admin ID to objectId " + err.Error(),
		})
	}

	// Define filters for each collection
	customerFilter := bson.M{"isBlocked": false, "isDeleted": false}
	recoveryHomeFilter := bson.M{"isDeleted": false, "createdBy.id": objadminID}
	subadminFilter := bson.M{"isBlocked": false}

	// Count the number of documents in each collection
	customerCount, err1 := customersColl.CountDocuments(ctx, customerFilter)
	recoveryHomeCount, err2 := recoveryHomesColl.CountDocuments(ctx, recoveryHomeFilter)
	subadminCount, err3 := subadminColl.CountDocuments(ctx, subadminFilter)

	if err1 != nil || err2 != nil || err3 != nil {
		return c.Status(500).JSON(dashboard.GetAllCounts{
			Status:  false,
			Message: "Error while counting documents",
		})
	}

	opts := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetLimit(5)
	cursor, err := customersColl.Find(ctx, customerFilter, opts)
	if err != nil {
		return c.Status(500).JSON(dashboard.GetAllCounts{
			Status:  false,
			Message: "Error while fetching latest customers",
		})
	}
	defer cursor.Close(ctx)

	// Create a slice to store the customer data for response
	var latestCustomerData []dashboard.CustomerData

	// Iterate through the cursor and populate the response slice
	for cursor.Next(ctx) {
		var customer entity.CustomerEntity
		if err := cursor.Decode(&customer); err != nil {
			return c.Status(500).JSON(dashboard.GetAllCounts{
				Status:  false,
				Message: "Error while decoding latest customers",
			})
		}

		// Append the customer data to the response slice
		latestCustomerData = append(latestCustomerData, dashboard.CustomerData{
			Id:          customer.Id,
			Name:        customer.Name,
			Email:       customer.Email,
			Image:       customer.Image,
			PhoneNumber: dashboard.PhoneNumber(customer.PhoneNumber),
			CreatedAt:   customer.CreatedAt,
			UpdatedAt:   customer.UpdatedAt,
		})
	}

	return c.Status(200).JSON(dashboard.GetAllCounts{
		Status:           true,
		Message:          "Successfully counted documents in various collections.",
		CustomerCount:    customerCount,
		RecoverHomeCount: recoveryHomeCount,
		SubadminCount:    subadminCount,
		LatestCustomers:  latestCustomerData,
	})
}
