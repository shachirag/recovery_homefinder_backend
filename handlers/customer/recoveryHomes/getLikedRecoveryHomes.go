package recoveryhomeHandlers

import (
	"context"
	"math"
	"recovery_homefinder_backend/database"
	recoveryHome "recovery_homefinder_backend/dto/customer/recoveryHome"
	"recovery_homefinder_backend/entity"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ctx = context.Background()

// @Summary Get liked recovery homes With Pagination
// @Tags recovery homes in customer pannel
// @Summary Get liked recovery homes With Pagination
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param userId query string true "user ID"
// @Param page query int false "Page no. to fetch the liked recovery homes (default: 1)"
// @Param perPage query int false "Limit of liked recovery homes to fetch (default: 15)"
// @Produce json
// @Success 200 {object} recoveryHome.RecoveryHomesResDto
// @Router /customer/liked-recovery-homes [get]
func GetLikedRecoveryHomes(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("perPage", "15"))

	favouriteColl := database.GetCollection("favourite")
	userId := c.Query("userId")
	var userObjectId primitive.ObjectID
	if userId != "" {
		var err error
		userObjectId, err = primitive.ObjectIDFromHex(userId)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.RecoveryHomesResDto{
				Status:  false,
				Message: "Failed to convert id to objectId: " + err.Error(),
			})
		}
	}

	// Retrieve homeIds from favourite collection
	var homeIds []primitive.ObjectID
	filter := bson.M{"userId": userObjectId}

	cursor1, err := favouriteColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHome.RecoveryHomesResDto{
			Status:  false,
			Message: err.Error(),
		})
	}
	defer cursor1.Close(ctx)

	// var homeIds []primitive.ObjectID
	for cursor1.Next(ctx) {
		var favourite entity.FavouriteEntity
		if err := cursor1.Decode(&favourite); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(recoveryHome.RecoveryHomesResDto{
				Status:  false,
				Message: "Failed to decode user data: " + err.Error(),
			})
		}
		homeIds = append(homeIds, favourite.RecoveryHomeId)
	}

	if len(homeIds) == 0 {
		homeIds = []primitive.ObjectID{}
	}

	recoveryHomesColl := database.GetCollection("recoveryHomes")
	filter = bson.M{
		"isDeleted": false,
		"_id":       bson.M{"$in": homeIds},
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

		isFavourite := false
		for _, homeID := range homeIds {
			if recoverHome.Id == homeID {
				isFavourite = true
				break
			}
		}

		recoverHome.IsLike = isFavourite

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
