package handler

import (
	"net/http"

	"driver-service/internal/service"
	"shared/dto"

	"github.com/gin-gonic/gin"
)

// DriverHandler - sürücülerle ilgili HTTP isteklerini yönetiyor
type DriverHandler struct {
	service *service.DriverService
}

// NewDriverHandler - yeni bir driver handler oluşturuyor
func NewDriverHandler(service *service.DriverService) *DriverHandler {
	return &DriverHandler{service: service}
}

// Create - POST /api/v1/drivers endpoint'ini handle ediyor (yeni sürücü ekliyor)
func (h *DriverHandler) Create(c *gin.Context) {
	var req dto.CreateDriverRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	driver, err := h.service.CreateDriver(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, driver)
}

// GetAll - GET /api/v1/drivers endpoint'ini handle ediyor (tüm sürücüleri getiriyor)
func (h *DriverHandler) GetAll(c *gin.Context) {
	drivers, err := h.service.GetAllDrivers(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, drivers)
}

// GetByID - GET /api/v1/drivers/:id endpoint'ini handle ediyor (tek sürücü getiriyor)
func (h *DriverHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	driver, err := h.service.GetDriverByID(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "invalid ID format" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "Driver not found"})
		return
	}

	c.JSON(http.StatusOK, driver)
}

// Update - PUT /api/v1/drivers/:id endpoint'ini handle ediyor (sürücü bilgilerini güncelliyor)
func (h *DriverHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req dto.UpdateDriverRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.UpdateDriver(c.Request.Context(), id, &req); err != nil {
		if err.Error() == "invalid ID format" || err.Error() == "no fields to update" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Driver updated successfully"})
}

// UpdateLocation - PATCH /api/v1/drivers/:id/location endpoint'ini handle ediyor (sadece konum güncelliyor)
func (h *DriverHandler) UpdateLocation(c *gin.Context) {
	id := c.Param("id")

	var req dto.UpdateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.UpdateDriverLocation(c.Request.Context(), id, &req); err != nil {
		if err.Error() == "invalid ID format" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Location updated successfully"})
}

// Delete - DELETE /api/v1/drivers/:id endpoint'ini handle ediyor (sürücüyü siliyor)
func (h *DriverHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.DeleteDriver(c.Request.Context(), id); err != nil {
		if err.Error() == "invalid ID format" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Driver deleted successfully"})
}

// GetNearby - POST /api/v1/drivers/nearby endpoint'ini handle ediyor (yakındaki sürücüleri buluyor)
func (h *DriverHandler) GetNearby(c *gin.Context) {
	var req dto.NearbyDriverRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	drivers, err := h.service.GetNearbyDrivers(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"count":   len(drivers),
		"drivers": drivers,
	})
}
