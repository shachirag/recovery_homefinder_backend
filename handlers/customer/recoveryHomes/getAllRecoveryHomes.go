package recoveryhomeHandlers

import (
	"math"
	"recovery_homefinder_backend/database"
	recoveryHome "recovery_homefinder_backend/dto/customer/recoveryHome"
	"recovery_homefinder_backend/entity"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// var ctx = context.Background()

// @Summary Get recovery homes With Pagination
// @Tags recovery homes in customer pannel
// @Summary Get recovery homes With Pagination
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param userId query string false "user ID"
// @Param page query int false "Page no. to fetch the recovery homes (default: 1)"
// @Param perPage query int false "Limit of recovery homes to fetch (default: 15)"
// @Param priceRangePerWeek query string false "Search recovery homes by priceRangePerWeek seperated by comma (100-200)"
// @Param level query string false "Search recovery homes by level seperated by comma (,)"
// @Param medicationAssistedTreatment query string false "Search recovery homes by medicationAssistedTreatment"
// @Param narrAccreditedOrCertified query string false "Search recovery homes by narrAccreditedOrCertified"
// @Param gender query string false "Search recovery homes by gender seperated by comma (,)"
// @Param paymentType query string false "Search recovery homes by paymentType seperated by comma (,)"
// @Param typeOfStructure query string false "Search recovery homes by typeOfStructure seperated by comma (,)"
// @Param transportOptions query string false "Search recovery homes by transportOptions seperated by comma (,)"
// @Param adaComplaint query string false "Search recovery homes by adaComplaint"
// @Param additionalDetails query string false "Search recovery homes by additionalDetails seperated by comma (,)"
// @Param long query float64 false "Longitude for memories sorting (required for distance sorting)"
// @Param lat query float64 false "Latitude for memories sorting (required for distance sorting)"
// @Produce json
// @Success 200 {object} recoveryHome.RecoveryHomesResDto
// @Router /customer/recovery-homes [get]
func GetAllRecoveryHomes(c *fiber.Ctx) error {

	favouriteColl := database.GetCollection("favourite")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("perPage", "10"))
	priceRangePerWeek := c.Query("priceRangePerWeek", "")
	level := c.Query("level", "")
	medicationAssistedTreatment := c.Query("medicationAssistedTreatment", "")
	narrAccreditedOrCertified := c.Query("narrAccreditedOrCertified", "")
	gender := c.Query("gender", "")
	paymentType := c.Query("paymentType", "")
	typeOfStructure := c.Query("typeOfStructure", "")
	transportOptions := c.Query("transportOptions", "")
	adaComplaint := c.Query("adaComplaint", "")
	additionalDetails := c.Query("additionalDetails", "")

	recoveryHomesColl := database.GetCollection("recoveryHomes")

	// Check if userId is provided in the query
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

	var lat, long float64
	latParam := c.Query("lat")
	longParam := c.Query("long")
	var err error

	if latParam != "" && longParam != "" {
		lat, err = strconv.ParseFloat(latParam, 64)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.RecoveryHomesResDto{
				Status:  false,
				Message: "Invalid latitude format",
			})
		}

		long, err = strconv.ParseFloat(longParam, 64)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.RecoveryHomesResDto{
				Status:  false,
				Message: "Invalid longitude format",
			})
		}
	}

	filter := bson.M{
		"isDeleted": false,
	}

	if latParam != "" && longParam != "" {
		filter["location"] = bson.M{
			"$nearSphere": bson.M{
				"$geometry": bson.M{
					"type":        "Point",
					"coordinates": []float64{long, lat},
				},
				"$maxDistance": 80467.2,
			},
		}
	}

	// Retrieve homeIds from favourite collection
	var homeIds []primitive.ObjectID
	filter = bson.M{"userId": userObjectId}
	cursor1, err := favouriteColl.Find(ctx, filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHome.RecoveryHomesResDto{
			Status:  false,
			Message: err.Error(),
		})
	}
	defer cursor1.Close(ctx)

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

	if priceRangePerWeek != "" {
		priceRangePerWeekFilter := strings.Split(priceRangePerWeek, "-")

		if len(priceRangePerWeekFilter) == 2 {
			minPrice, err := strconv.ParseFloat(priceRangePerWeekFilter[0], 64)
			maxPrice, err := strconv.ParseFloat(priceRangePerWeekFilter[1], 64)
			if err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(recoveryHome.RecoveryHomesResDto{
					Status:  false,
					Message: "Invalid price range format",
				})
			}

			priceFilter := bson.M{
				"pricePerBedWeekly": bson.M{
					"$gte": minPrice,
					"$lte": maxPrice,
				},
			}
			filter["$or"] = []bson.M{priceFilter}
		}
	}

	if level != "" {
		levelFilter := strings.Split(level, ",")
		filter["level"] = bson.M{"$in": levelFilter}
	}

	if medicationAssistedTreatment != "" {
		filter["medicationAssistedTreatment"] = bson.M{"$regex": medicationAssistedTreatment, "$options": "i"}
	}

	if narrAccreditedOrCertified != "" {
		filter["narrAccreditedOrCertified"] = bson.M{"$regex": narrAccreditedOrCertified, "$options": "i"}
	}

	if gender != "" {
		genderFilter := strings.Split(gender, ",")
		filter["gender"] = bson.M{"$in": genderFilter}
	}

	if paymentType != "" {
		paymentTypeFilter := strings.Split(paymentType, ",")
		filter["paymentType"] = bson.M{"$in": paymentTypeFilter}
	}

	if typeOfStructure != "" {
		typeOfStructureFilter := strings.Split(typeOfStructure, ",")
		filter["typeOfStructure"] = bson.M{"$in": typeOfStructureFilter}
	}

	if transportOptions != "" {
		transportOptionsFilter := strings.Split(transportOptions, ",")
		filter["transportOptions"] = bson.M{"$in": transportOptionsFilter}
	}

	if adaComplaint != "" {
		filter["adaComplaint"] = bson.M{"$regex": adaComplaint, "$options": "i"}
	}

	if additionalDetails != "" {
		additionalDetailsFilter := strings.Split(additionalDetails, ",")
		filter["additionalDetails"] = bson.M{"$in": additionalDetailsFilter}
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

		// Check if the RecoveryHomeId and UserId match in the favourite collection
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
		Message:      "recovery homes fetched successfully",
		RecoveryHome: response,
	})
}
