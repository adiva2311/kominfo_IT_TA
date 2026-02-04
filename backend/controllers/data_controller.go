package controllers

import (
	"kominfo_it/dto"
	"kominfo_it/models"
	"kominfo_it/repositories"
	"kominfo_it/services"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

type DataController interface {
	CreateData(c *echo.Context) error
	UpdateData(c *echo.Context) error
	GetAllData(c *echo.Context) error
	DeleteData(c *echo.Context) error
}

type DataControllerImpl struct {
	DataService services.DataService
}

// CreateData implements [DataController].
func (d *DataControllerImpl) CreateData(c *echo.Context) error {
	userPayload := new(models.Data)
	err := c.Bind(userPayload)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse{
			Status:  http.StatusBadRequest,
			Message: "Failed to bind request body : " + err.Error(),
		})
	}

	data, err := d.DataService.CreateData(&models.Data{
		Name:    userPayload.Name,
		Address: userPayload.Address,
		KTP:     userPayload.KTP,
		Phone:   userPayload.Phone,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ApiResponse{
			Status:  http.StatusInternalServerError,
			Message: "Failed to create data: " + err.Error(),
		})
	}

	apiResponse := dto.ApiResponse{
		Status:  http.StatusOK,
		Message: "Data created successfully",
		Data:    data,
	}

	return c.JSON(http.StatusOK, apiResponse)
}

// DeleteData implements [DataController].
func (d *DataControllerImpl) DeleteData(c *echo.Context) error {
	idString := c.Param("id")
	id, err := strconv.Atoi(idString)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse{
			Status:  http.StatusBadRequest,
			Message: "Invalid ID parameter: " + err.Error(),
		})
	}

	err = d.DataService.DeleteData(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ApiResponse{
			Status:  http.StatusInternalServerError,
			Message: "Failed to delete data: " + err.Error(),
		})
	}

	apiResponse := dto.ApiResponse{
		Status:  http.StatusOK,
		Message: "Data deleted successfully",
	}

	return c.JSON(http.StatusOK, apiResponse)
}

// GetAllData implements [DataController].
func (d *DataControllerImpl) GetAllData(c *echo.Context) error {
	data, err := d.DataService.GetAllData()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ApiResponse{
			Status:  http.StatusInternalServerError,
			Message: "Failed to retrieve data: " + err.Error(),
		})
	}

	apiResponse := dto.ApiResponse{
		Status:  http.StatusOK,
		Message: "Data retrieved successfully",
		Data:    data,
	}

	return c.JSON(http.StatusOK, apiResponse)
}

// UpdateData implements [DataController].
func (d *DataControllerImpl) UpdateData(c *echo.Context) error {
	idString := c.Param("id")
	id, err := strconv.Atoi(idString)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse{
			Status:  http.StatusBadRequest,
			Message: "Invalid ID parameter: " + err.Error(),
		})
	}

	userPayload := new(models.Data)
	err = c.Bind(userPayload)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse{
			Status:  http.StatusBadRequest,
			Message: "Failed to bind request body : " + err.Error(),
		})
	}

	updatedData, err := d.DataService.UpdateData(id, &models.Data{
		Name:    userPayload.Name,
		Address: userPayload.Address,
		KTP:     userPayload.KTP,
		Phone:   userPayload.Phone,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ApiResponse{
			Status:  http.StatusInternalServerError,
			Message: "Failed to update data: " + err.Error(),
		})
	}

	apiResponse := dto.ApiResponse{
		Status:  http.StatusOK,
		Message: "Data updated successfully",
		Data:    updatedData,
	}

	return c.JSON(http.StatusOK, apiResponse)
}

func NewDataController(db *gorm.DB) DataController {
	dataService := services.NewDataService(repositories.NewDataRepository(db))
	return &DataControllerImpl{
		DataService: dataService,
	}
}
