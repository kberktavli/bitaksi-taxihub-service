package dto

import "shared/model"

// CreateDriverRequest - yeni sürücü eklerken gönderilen bilgiler
type CreateDriverRequest struct {
	FirstName string  `json:"firstName" binding:"required"`
	LastName  string  `json:"lastName" binding:"required"`
	Plate     string  `json:"plate" binding:"required"`
	TaxiType  string  `json:"taksiType" binding:"required"`
	CarBrand  string  `json:"carBrand" binding:"required"`
	CarModel  string  `json:"carModel" binding:"required"`
	Lat       float64 `json:"lat" binding:"required"`
	Lon       float64 `json:"lon" binding:"required"`
}

// UpdateDriverRequest - sürücü bilgilerini güncellerken gönderilen bilgiler
type UpdateDriverRequest struct {
	FirstName string  `json:"firstName"`
	LastName  string  `json:"lastName"`
	Plate     string  `json:"plate"`
	TaxiType  string  `json:"taksiType"`
	CarBrand  string  `json:"carBrand"`
	CarModel  string  `json:"carModel"`
	Lat       float64 `json:"lat"`
	Lon       float64 `json:"lon"`
}

// UpdateLocationRequest - sadece sürücünün konumunu güncellerken kullanıyoruz
type UpdateLocationRequest struct {
	Lat float64 `json:"lat" binding:"required"`
	Lon float64 `json:"lon" binding:"required"`
}

// NearbyDriverRequest - yakındaki sürücüleri ararken kullanılan bilgiler
type NearbyDriverRequest struct {
	Lat    float64 `json:"lat" binding:"required"`
	Lon    float64 `json:"lon" binding:"required"`
	Radius float64 `json:"radius"` // km cinsinden, varsayılan 6km
}

// DriverWithDistance - sürücü bilgileri + hesaplanan mesafe bilgisi
type DriverWithDistance struct {
	model.Driver
	Distance float64 `json:"distance"` // km cinsinden mesafe
}
