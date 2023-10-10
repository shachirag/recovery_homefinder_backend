package subadminHandlers

import (
	"math"
	"recovery_homefinder_backend/database"
	subadmins "recovery_homefinder_backend/dto/admin/subadmin"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Get recovery homes With Pagination
// @Tags recovery homes in admin pannel
// @Summary Get recovery homes With Pagination
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
// @Param subadminId query string true "Search recovery homes by subadminId"
// @Param page query int false "Page no. to fetch the recovery homes (default: 1)"
// @Param perPage query int false "Limit of recovery homes to fetch (default: 15)"
// @Produce json
// @Success 200 {object} subadmins.GetSubadminRecoveryHomesResDto
// @Router /admin/get-subadmin-recovery-homes [get]
func GetRecoveryHomes(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("perPage", "15"))

	recoveryHomesColl := database.GetCollection("recoveryHomes")

	subadminID := c.Query("subadminId")
	// Check if the subadminId parameter is provided
	if subadminID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(subadmins.GetSubadminRecoveryHomesResDto{
			Status:  false,
			Message: "subadminId parameter is required",
		})
	}

	objSubadminID, err := primitive.ObjectIDFromHex(subadminID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(subadmins.GetSubadminRecoveryHomesResDto{
			Status:  false,
			Message: "Failed to convert subadmin ID to objectId " + err.Error(),
		})
	}

	filter := bson.M{
		"isDeleted": false,
	}

	filter["createdBy.id"] = objSubadminID

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * perPage

	cursor, err := recoveryHomesColl.Find(ctx, filter, sortOptions.SetSkip(int64(skip)).SetLimit(int64(perPage)))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(subadmins.GetSubadminRecoveryHomesResDto{
			Status:  false,
			Message: "Failed to fetch recovery homes: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := subadmins.GetSubadminRecoveryHomePaginationResDto{
		Total:         0,
		PerPage:       perPage,
		CurrentPage:   page,
		TotalPages:    0,
		RecoveryHomes: []subadmins.GetSubadminRecoveryHomesResponse{},
	}

	for cursor.Next(ctx) {
		var recoveryHome subadmins.GetSubadminRecoveryHomesResponse
		err := cursor.Decode(&recoveryHome)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(subadmins.GetSubadminRecoveryHomesResDto{
				Status:  false,
				Message: "Failed to decode recovery homes data: " + err.Error(),
			})
		}

		if len(recoveryHome.Images) > 0 {
			recoveryHome.FirstImage = recoveryHome.Images[0]
		}
		response.RecoveryHomes = append(response.RecoveryHomes, recoveryHome)
	}

	totalCount, err := recoveryHomesColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(subadmins.GetSubadminRecoveryHomesResDto{
			Status:  false,
			Message: "Failed to count recovery homes: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	return c.Status(fiber.StatusOK).JSON(subadmins.GetSubadminRecoveryHomesResDto{
		Status:       true,
		Message:      "recovery homes fetched successfully",
		RecoveryHome: response,
	})
}
