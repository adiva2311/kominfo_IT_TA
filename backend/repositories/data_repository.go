package repositories

import (
	"kominfo_it/models"

	"gorm.io/gorm"
)

type DataRepository interface {
	CreateData(data *models.Data) error
	UpdateData(id int, data *models.Data) error
	GetAllData() ([]models.Data, error)
	DeleteData(id int) error
}

type DataRepositoryImpl struct {
	DB *gorm.DB
}

// CreateData implements [DataRepository].
func (d *DataRepositoryImpl) CreateData(data *models.Data) error {
	return d.DB.Create(data).Error
}

// DeleteData implements [DataRepository].
func (d *DataRepositoryImpl) DeleteData(id int) error {
	result := d.DB.Delete(&models.Data{}, id)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

// GetAllData implements [DataRepository].
func (d *DataRepositoryImpl) GetAllData() ([]models.Data, error) {
	var data []models.Data
	result := d.DB.Find(&data)
	if result.Error != nil {
		return nil, result.Error
	}
	return data, result.Error
}

// UpdateData implements [DataRepository].
func (d *DataRepositoryImpl) UpdateData(id int, data *models.Data) error {
	result := d.DB.Model(&models.Data{}).Where("id = ?", id).Updates(data)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func NewDataRepository(db *gorm.DB) DataRepository {
	return &DataRepositoryImpl{
		DB: db,
	}
}
