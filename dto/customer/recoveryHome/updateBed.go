package recoveryHome

type UpdateBedReqDto struct {
	Beds int32 `json:"beds"`
}

type UpdateBedResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}
