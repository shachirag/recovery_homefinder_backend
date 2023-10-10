package recoveryhomeHandlers

import (
	"math"
	"recovery_homefinder_backend/database"
	recoveryHome "recovery_homefinder_backend/dto/customer/recoveryHome"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Get liked recovery homes With Pagination
// @Tags recovery homes in customer pannel
// @Summary Get liked recovery homes With Pagination
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the liked recovery homes (default: 1)"
// @Param perPage query int false "Limit of liked recovery homes to fetch (default: 15)"
// @Produce json
// @Success 200 {object} recoveryHome.RecoveryHomesResDto
// @Router /customer/liked-recovery-homes [get]
func GetLikedRecoveryHomes(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("perPage", "15"))

	recoveryHomesColl := database.GetCollection("recoveryHomes")
	filter := bson.M{
		"isDeleted": false,
		"isLike":    true,
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * perPage

	cursor, err := recoveryHomesColl.Find(ctx, filter, sortOptions.SetSkip(int64(skip)).SetLimit(int64(perPage)))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHome.RecoveryHomesResDto{
			Status:  false,
			Message: "Failed to fetch recovery homes: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := recoveryHome.RecoveryHomePaginationResDto{
		Total:         0,
		PerPage:       perPage,
		CurrentPage:   page,
		TotalPages:    0,
		RecoveryHomes: []recoveryHome.RecoveryHomesResponse{},
	}

	for cursor.Next(ctx) {
		var recoverHome recoveryHome.RecoveryHomesResponse
		err := cursor.Decode(&recoverHome)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(recoveryHome.RecoveryHomesResDto{
				Status:  false,
				Message: "Failed to decode recovery homes data: " + err.Error(),
			})
		}

		if len(recoverHome.Images) > 0 {
			recoverHome.FirstImage = recoverHome.Images[0]
		}
		response.RecoveryHomes = append(response.RecoveryHomes, recoverHome)
	}

	totalCount, err := recoveryHomesColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHome.RecoveryHomesResDto{
			Status:  false,
			Message: "Failed to count recovery homes: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	return c.Status(fiber.StatusOK).JSON(recoveryHome.RecoveryHomesResDto{
		Status:       true,
		Message:      "liked recovery homes fetched successfully",
		RecoveryHome: response,
	})
}
