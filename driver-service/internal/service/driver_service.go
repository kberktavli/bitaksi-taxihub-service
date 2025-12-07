package service

import (
	"context"
	"errors"
	"sort"

	"driver-service/internal/repository"
	"shared/dto"
	"shared/model"
	"shared/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const defaultRadiusKm = 6.0

// DriverService - sürücü işlemleri için iş mantığını yönetiyor
type DriverService struct {
	repo *repository.DriverRepository
}

// NewDriverService - yeni bir driver service oluşturuyor
func NewDriverService(repo *repository.DriverRepository) *DriverService {
	return &DriverService{repo: repo}
}

// CreateDriver - yeni bir sürücü oluşturuyor
func (s *DriverService) CreateDriver(ctx context.Context, req *dto.CreateDriverRequest) (*model.Driver, error) {
	driver := &model.Driver{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Plate:     req.Plate,
		TaxiType:  req.TaxiType,
		CarBrand:  req.CarBrand,
		CarModel:  req.CarModel,
		Location: model.Location{
			Lat: req.Lat,
			Lon: req.Lon,
		},
	}

	result, err := s.repo.Create(ctx, driver)
	if err != nil {
		return nil, err
	}

	driver.ID = result.InsertedID.(primitive.ObjectID)
	return driver, nil
}

// GetAllDrivers - tüm sürücüleri getiriyor
func (s *DriverService) GetAllDrivers(ctx context.Context) ([]model.Driver, error) {
	drivers, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	if drivers == nil {
		return []model.Driver{}, nil
	}

	return drivers, nil
}

// GetDriverByID - ID'ye göre sürücü buluyor
func (s *DriverService) GetDriverByID(ctx context.Context, id string) (*model.Driver, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid ID format")
	}

	return s.repo.FindByID(ctx, objectID)
}

// UpdateDriver - sürücü bilgilerini güncelliyor
func (s *DriverService) UpdateDriver(ctx context.Context, id string, req *dto.UpdateDriverRequest) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid ID format")
	}

	update := bson.M{}
	if req.FirstName != "" {
		update["firstName"] = req.FirstName
	}
	if req.LastName != "" {
		update["lastName"] = req.LastName
	}
	if req.Plate != "" {
		update["plate"] = req.Plate
	}
	if req.TaxiType != "" {
		update["taxiType"] = req.TaxiType
	}
	if req.CarBrand != "" {
		update["carBrand"] = req.CarBrand
	}
	if req.CarModel != "" {
		update["carModel"] = req.CarModel
	}
	if req.Lat != 0 || req.Lon != 0 {
		update["location"] = model.Location{Lat: req.Lat, Lon: req.Lon}
	}

	if len(update) == 0 {
		return errors.New("no fields to update")
	}

	_, err = s.repo.Update(ctx, objectID, update)
	return err
}

// UpdateDriverLocation - sadece sürücünün konumunu güncelliyor
func (s *DriverService) UpdateDriverLocation(ctx context.Context, id string, req *dto.UpdateLocationRequest) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid ID format")
	}

	_, err = s.repo.UpdateLocation(ctx, objectID, req.Lat, req.Lon)
	return err
}

// DeleteDriver - sürücüyü siliyor
func (s *DriverService) DeleteDriver(ctx context.Context, id string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid ID format")
	}

	_, err = s.repo.Delete(ctx, objectID)
	return err
}

// GetNearbyDrivers - belirtilen yarıçap içindeki sürücüleri buluyor ve yakından uzağa sıralıyor
func (s *DriverService) GetNearbyDrivers(ctx context.Context, req *dto.NearbyDriverRequest) ([]dto.DriverWithDistance, error) {
	// Yarıçap belirtilmemişse varsayılan değeri kullan
	radius := req.Radius
	if radius <= 0 {
		radius = defaultRadiusKm
	}

	// Önce tüm sürücüleri getiriyoruz
	drivers, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	// Her sürücü için mesafeyi hesaplayıp filtre ediyoruz
	var nearbyDrivers []dto.DriverWithDistance
	for _, driver := range drivers {
		distance := utils.Haversine(req.Lat, req.Lon, driver.Location.Lat, driver.Location.Lon)

		if distance <= radius {
			nearbyDrivers = append(nearbyDrivers, dto.DriverWithDistance{
				Driver:   driver,
				Distance: distance,
			})
		}
	}

	// Mesafeye göre sıralıyoruz (yakından uzağa)
	sort.Slice(nearbyDrivers, func(i, j int) bool {
		return nearbyDrivers[i].Distance < nearbyDrivers[j].Distance
	})

	return nearbyDrivers, nil
}
