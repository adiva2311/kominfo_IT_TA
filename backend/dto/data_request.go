package dto

type DataRequest struct {
	Name    string `json:"name" binding:"required"`
	Address string `json:"address" binding:"required"`
	KTP     string `json:"ktp" binding:"required"`
	Phone   string `json:"phone" binding:"required"`
}
