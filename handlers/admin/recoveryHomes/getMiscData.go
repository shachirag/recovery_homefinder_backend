package recoveryHomesHandlers

import (
	"recovery_homefinder_backend/database"
	recoveryHomes "recovery_homefinder_backend/dto/admin/recoveryHome"
	"recovery_homefinder_backend/entity"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

// @Summary Fetch All levels, genders, transportationOptions, typesOfStructure, paymentTypes, addionalDetails
// @Description Fetch All levels, genders, transportationOptions, typesOfStructure, paymentTypes, addionalDetails
// @Tags recovery homes in admin pannel
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} recoveryHomes.MiscDataResDto
// @Router /admin/get-misc-data [get]
func FetchAllMiscData(c *fiber.Ctx) error {
	// Get the misc collection
	miscColl := database.GetCollection("misc")

	// Fetch the phases data
	var levelData entity.MiscEntity
	levelFilter := bson.M{"_id": "level"} // Use the ID of the "level" document
	err := miscColl.FindOne(ctx, levelFilter).Decode(&levelData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.MiscDataResDto{
			Status:  false,
			Message: "Failed to fetch level data: " + err.Error(),
		})
	}

	// Fetch the gender data
	var genderData entity.MiscEntity
	genderFilter := bson.M{"_id": "gender"} // Use the ID of the "genderData" document
	err = miscColl.FindOne(ctx, genderFilter).Decode(&genderData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.MiscDataResDto{
			Status:  false,
			Message: "Failed to fetch gender data: " + err.Error(),
		})
	}

	// Fetch the transportationOptionsData data
	var transportationOptionsData entity.MiscEntity
	transportationOptionsFilter := bson.M{"_id": "transportationOptions"} // Use the ID of the "transportationOptionsData" document
	err = miscColl.FindOne(ctx, transportationOptionsFilter).Decode(&transportationOptionsData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.MiscDataResDto{
			Status:  false,
			Message: "Failed to fetch transportationOptions data: " + err.Error(),
		})
	}

	// Fetch the typeOfStructure data
	var typeOfStructureData entity.MiscEntity
	typeOfStructureFilter := bson.M{"_id": "typeOfStructure"} // Use the ID of the "typeOfStructureData" document
	err = miscColl.FindOne(ctx, typeOfStructureFilter).Decode(&typeOfStructureData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.MiscDataResDto{
			Status:  false,
			Message: "Failed to fetch typeOfStructure data: " + err.Error(),
		})
	}

	// Fetch the paymentTypes data
	var paymentTypesData entity.MiscEntity
	paymentTypesFilter := bson.M{"_id": "paymentTypes"} // Use the ID of the "paymentTypes" document
	err = miscColl.FindOne(ctx, paymentTypesFilter).Decode(&paymentTypesData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.MiscDataResDto{
			Status:  false,
			Message: "Failed to fetch paymentTypes data: " + err.Error(),
		})
	}

	// Fetch the additionalDetails data
	var additionalDetailsData entity.MiscEntity
	additionalDetailsFilter := bson.M{"_id": "additionalDetails"} // Use the ID of the "additionalDetailsData" document
	err = miscColl.FindOne(ctx, additionalDetailsFilter).Decode(&additionalDetailsData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(recoveryHomes.MiscDataResDto{
			Status:  false,
			Message: "Failed to fetch additionalDetails data: " + err.Error(),
		})
	}

	// Prepare the response
	response := recoveryHomes.MiscDataResDto{
		Status:  true,
		Message: "Miscellaneous data fetched successfully",
		Data: recoveryHomes.MiscDataRes{
			Level:                 levelData.Level,
			Gender:                genderData.Gender,
			PaymentTypes:          paymentTypesData.PaymentTypes,
			AdditionalDetails:     additionalDetailsData.AdditionalDetails,
			TypeOfStructure:       typeOfStructureData.TypeOfStructure,
			TransportationOptions: transportationOptionsData.TransportationOptions,
		},
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
