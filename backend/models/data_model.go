package models

type Data struct {
	ID      int    `json:"id" gorm:"primaryKey"`
	Name    string `json:"name"`
	Address string `json:"address"`
	KTP     string `json:"ktp"`
	Phone   string `json:"phone"`
}
