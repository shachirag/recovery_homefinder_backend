package recoveryHomesHandlers

import (
	"math"
	"recovery_homefinder_backend/database"
	recoveryHomes "recovery_homefinder_backend/dto/admin/recoveryHome"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Get recovery homes With Pagination
// @Tags recovery homes in admin pannel
// @Summary Get recovery homes With Pagination
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the recovery homes (default: 1)"
// @Param perPage query int false "Limit of recovery homes to fetch (default: 15)"
// @Param guestHouseName query string false "Search recovery homes by guestHouseName"
// @Produce json
// @Success 200 {object} recoveryHomes.GetRecoveryHomesResDto
// @Router /admin/get-recovery-homes [get]
func GetRecoveryHomes(c *fiber.Ctx) error {

	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("perPage", "15"))
	guestHouseName := c.Query("guestHouseName", "")

	recoveryHomesColl := database.GetCollection("recoveryHomes")
	filter := bson.M{
		"isDeleted": false,
	}

	if guestHouseName != "" {
		filter["guestHouseName"] = bson.M{"$regex": guestHouseName, "$options": "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * perPage

	cursor, err := recoveryHomesColl.Find(ctx, filter, sortOptions.SetSkip(int64(skip)).SetLimit(int64(perPage)))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.GetRecoveryHomesResDto{
			Status:  false,
			Message: "Failed to fetch recovery homes: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := recoveryHomes.GetRecoveryHomePaginationResDto{
		Total:         0,
		PerPage:       perPage,
		CurrentPage:   page,
		TotalPages:    0,
		RecoveryHomes: []recoveryHomes.GetRecoveryHomesResponse{},
	}

	for cursor.Next(ctx) {
		var recoveryHome recoveryHomes.GetRecoveryHomesResponse
		err := cursor.Decode(&recoveryHome)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.GetRecoveryHomesResDto{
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
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.GetRecoveryHomesResDto{
			Status:  false,
			Message: "Failed to count recovery homes: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	return c.Status(fiber.StatusOK).JSON(recoveryHomes.GetRecoveryHomesResDto{
		Status:       true,
		Message:      "recovery homes fetched successfully",
		RecoveryHome: response,
	})
}
