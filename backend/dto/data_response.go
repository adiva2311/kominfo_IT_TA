package dto

import "kominfo_it/models"

type DataResponse struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	KTP     string `json:"ktp"`
	Phone   string `json:"phone"`
}

func ToDataResponse(dataModel *models.Data) *DataResponse {
	return &DataResponse{
		ID:      dataModel.ID,
		Name:    dataModel.Name,
		Address: dataModel.Address,
		KTP:     dataModel.KTP,
		Phone:   dataModel.Phone,
	}
}
