package recoveryhomeHandlers

import (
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

// @Summary Get subadmin homes
// @Tags recovery homes in customer pannel
// @Description Get subadmin homes
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param subadminId query string false "subadmin ID"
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
// @Produce json
// @Success 200 {object} recoveryHome.SubadminRecoveryHomesResDto
// @Router /customer/subadmin-recovery-homes [get]
func GetSubadminHomes(c *fiber.Ctx) error {

	var (
		recoveryHomesColl = database.GetCollection("recoveryHomes")
	)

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

		firstImage := home.Images[0]

		isFavourite := false
		// for _, homeID := range homeIds {
		// 	if recoverHome.Id == homeID {
		// 		isFavourite = true
		// 		break
		// 	}
		// }

		homesData = append(homesData, recoveryHome.SubadminRecoveryHomesResponse{
			Id:                home.Id,
			GuestHouseName:    home.GuestHouseName,
			Location:          recoveryHome.Location(home.Location),
			PricePerBedWeekly: home.PricePerBedWeekly,
			BedsAvailable:     home.BedsAvailable,
			FirstImage:        firstImage,
			IsLike:            isFavourite,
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
