package home

import (
	"math"
	"recovery_homefinder_backend/database"
	homeHandler "recovery_homefinder_backend/dto/subadmin/recoveryHome"
	"recovery_homefinder_backend/entity"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @Summary Get recovery homes With Pagination
// @Tags recovery homes in subadmin pannel
// @Summary Get recovery homes With Pagination
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param createdById query string false "subadminId to fetch the recovery homes"
// @Param page query int false "Page no. to fetch the recovery homes (default: 1)"
// @Param perPage query int false "Limit of recovery homes to fetch (default: 15)"
// @Param guestHouseName query string false "Search recovery homes by guestHouseName"
// @Produce json
// @Success 200 {object} homeHandler.GetRecoveryHomesResDto
// @Router /subadmin/get-recovery-homes [get]
func GetRecoveryHomes(c *fiber.Ctx) error {

	var (
		subadmin entity.SubadminEntity
	)

	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("perPage", "15"))
	guestHouseName := c.Query("guestHouseName", "")
	subadminId := c.Query("createdById", "")

	if subadminId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(homeHandler.GetRecoveryHomesResDto{
			Status:  false,
			Message: "subadminId is required",
		})
	}

	objID, err := primitive.ObjectIDFromHex(subadminId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(homeHandler.GetRecoveryHomesResDto{
			Status:  false,
			Message: "Invalid subadmin ID",
		})
	}

	subadminColl := database.GetCollection("subadmin")
	err = subadminColl.FindOne(ctx, bson.M{"_id": objID}).Decode(&subadmin)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(homeHandler.GetRecoveryHomesResDto{
			Status:  false,
			Message: "Failed to fetch subadmin data: " + err.Error(),
		})
	}

	// Check if subadmin is blocked
	if subadmin.IsBlocked {
		return c.Status(fiber.StatusUnauthorized).JSON(homeHandler.GetRecoveryHomesResDto{
			Status:  false,
			Message: "You are blocked by the administrator",
		})
	}

	recoveryHomesColl := database.GetCollection("recoveryHomes")
	filter := bson.M{
		"isDeleted":    false,
		"createdBy.id": objID,
	}

	if guestHouseName != "" {
		filter["guestHouseName"] = bson.M{"$regex": guestHouseName, "$options": "i"}
	}

	sortOptions := options.Find().SetSort(bson.M{"updatedAt": -1})

	skip := (page - 1) * perPage

	cursor, err := recoveryHomesColl.Find(ctx, filter, sortOptions.SetSkip(int64(skip)).SetLimit(int64(perPage)))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(homeHandler.GetRecoveryHomesResDto{
			Status:  false,
			Message: "Failed to fetch recovery homes: " + err.Error(),
		})
	}
	defer cursor.Close(ctx)

	response := homeHandler.GetRecoveryHomePaginationResDto{
		Total:         0,
		PerPage:       perPage,
		CurrentPage:   page,
		TotalPages:    0,
		RecoveryHomes: []homeHandler.GetRecoveryHomesResponse{},
	}

	for cursor.Next(ctx) {
		var recoveryHome homeHandler.GetRecoveryHomesResponse
		err := cursor.Decode(&recoveryHome)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(homeHandler.GetRecoveryHomesResDto{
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
		return c.Status(fiber.StatusInternalServerError).JSON(homeHandler.GetRecoveryHomesResDto{
			Status:  false,
			Message: "Failed to count recovery homes: " + err.Error(),
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	return c.Status(fiber.StatusOK).JSON(homeHandler.GetRecoveryHomesResDto{
		Status:       true,
		Message:      "recovery homes fetched successfully",
		RecoveryHome: response,
	})
}
