package services

import (
	"kominfo_it/dto"
	"kominfo_it/models"
	"kominfo_it/repositories"
)

type DataService interface {
	CreateData(dataReq *models.Data) (*dto.DataResponse, error)
	UpdateData(id int, dataReq *models.Data) (*dto.DataResponse, error)
	GetAllData() ([]dto.DataResponse, error)
	DeleteData(id int) error
}

type DataServiceImpl struct {
	DataRepo repositories.DataRepository
}

// CreateData implements [DataService].
func (d *DataServiceImpl) CreateData(dataReq *models.Data) (*dto.DataResponse, error) {
	request := &models.Data{
		Name:    dataReq.Name,
		Address: dataReq.Address,
		KTP:     dataReq.KTP,
		Phone:   dataReq.Phone,
	}

	err := d.DataRepo.CreateData(request)
	if err != nil {
		return nil, err
	}

	return dto.ToDataResponse(request), nil
}

// DeleteData implements [DataService].
func (d *DataServiceImpl) DeleteData(id int) error {
	err := d.DataRepo.DeleteData(id)
	if err != nil {
		return err
	}

	return nil
}

// GetAllData implements [DataService].
func (d *DataServiceImpl) GetAllData() ([]dto.DataResponse, error) {
	data, err := d.DataRepo.GetAllData()
	if err != nil {
		return nil, err
	}

	var dataResponses []dto.DataResponse
	for _, item := range data {
		dataResponses = append(dataResponses, *dto.ToDataResponse(&item))
	}

	return dataResponses, nil
}

// UpdateData implements [DataService].
func (d *DataServiceImpl) UpdateData(id int, dataReq *models.Data) (*dto.DataResponse, error) {
	updateData := &models.Data{
		Name:    dataReq.Name,
		Address: dataReq.Address,
		KTP:     dataReq.KTP,
		Phone:   dataReq.Phone,
	}

	err := d.DataRepo.UpdateData(id, updateData)
	if err != nil {
		return nil, err
	}

	updatedData := &models.Data{
		ID:      id,
		Name:    updateData.Name,
		Address: updateData.Address,
		KTP:     updateData.KTP,
		Phone:   updateData.Phone,
	}

	return dto.ToDataResponse(updatedData), nil
}

func NewDataService(dataRepo repositories.DataRepository) DataService {
	return &DataServiceImpl{
		DataRepo: dataRepo,
	}
}
