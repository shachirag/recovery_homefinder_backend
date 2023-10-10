package subadminHandlers

import (
	"math"
	"recovery_homefinder_backend/database"
	"recovery_homefinder_backend/dto/admin/subadmin"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Get subadmins With Pagination
// @Tags subadmin in admin pannel
// @Summary Get subadmins With Pagination
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param page query int false "Page no. to fetch the recovery homes (default: 1)"
// @Param perPage query int false "Limit of subadmins to fetch (default: 15)"
// @Param name query string false "Search subadmins by name"
// @Produce json
// @Success 200 {object} subadmins.GetSubadminResDto
// @Router /admin/get-subadmins [get]
func GetSubadmins(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("perPage", "15"))
	name := c.Query("name", "")

	subadminColl := database.GetCollection("subadmin")
	filter := bson.M{
		// "isDeleted": false,
	}

	if name != "" {
		filter["name"] = bson.M{"$regex": name, "$options": "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * perPage

	cursor, err := subadminColl.Find(ctx, filter, sortOptions.SetSkip(int64(skip)).SetLimit(int64(perPage)))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(subadmins.GetSubadminResDto{
			Status:  false,
			Message: "Failed to fetch subadmins: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := subadmins.GetSubadminPaginationResDto{
		Total:       0,
		PerPage:     perPage,
		CurrentPage: page,
		TotalPages:  0,
		Subadmins:   []subadmins.GetSubadminResponse{},
	}

	for cursor.Next(ctx) {
		var subadminData subadmins.GetSubadminResponse
		err := cursor.Decode(&subadminData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(subadmins.GetSubadminResDto{
				Status:  false,
				Message: "Failed to decode subadmins data: " + err.Error(),
			})
		}
		response.Subadmins = append(response.Subadmins, subadminData)
	}

	totalCount, err := subadminColl.CountDocuments(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(subadmins.GetSubadminResDto{
			Status:  false,
			Message: "Failed to count subadmins: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	return c.Status(fiber.StatusOK).JSON(subadmins.GetSubadminResDto{
		Status:   true,
		Message:  "subadmins fetched successfully",
		Subadmin: response,
	})
}
