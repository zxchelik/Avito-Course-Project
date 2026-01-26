package courier

import (
	"context"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
)

type CourierService struct {
	courierRepository courierRepository
}

func NewCourierService(courierRepository courierRepository) *CourierService {
	return &CourierService{courierRepository: courierRepository}
}

func (s *CourierService) Create(ctx context.Context, data model.CourierCreate) (*model.Courier, error) {
	if data.Name == "" || data.Phone == "" {
		return nil, ErrArgumentMissing
	}

	transportType, err := normalizeTransportType(data.TransportType)
	if err != nil {
		return nil, err
	}

	courier := &model.Courier{
		Name:          data.Name,
		Phone:         data.Phone,
		Status:        model.CourierStatusAvailable,
		TransportType: transportType,
	}

	created, err := s.courierRepository.Create(ctx, courier)
	if err != nil {
		return nil, mapRepositoryError(err)
	}

	return created, nil
}

func (s *CourierService) Get(ctx context.Context, id int) (*model.Courier, error) {
	if id <= 0 {
		return nil, ErrInvalidId
	}

	courier, err := s.courierRepository.Get(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
	}

	return courier, nil
}

func (s *CourierService) GetAll(ctx context.Context) ([]*model.Courier, error) {
	couriers, err := s.courierRepository.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	return couriers, nil
}

func (s *CourierService) Update(ctx context.Context, data model.CourierUpdate) (*model.Courier, error) {
	if data.ID <= 0 {
		return nil, ErrInvalidId
	}

	transportType, err := normalizeTransportType(data.TransportType)
	if err != nil {
		return nil, err
	}

	courier := &model.Courier{
		ID:            data.ID,
		Name:          data.Name,
		Phone:         data.Phone,
		Status:        data.Status,
		TransportType: transportType,
	}

	updated, err := s.courierRepository.Update(ctx, courier)
	if err != nil {
		return nil, mapRepositoryError(err)
	}

	return updated, nil
}

func normalizeTransportType(t model.CourierTransportType) (model.CourierTransportType, error) {
	switch t {
	case "":
		return model.CourierTransportTypeOnFoot, nil
	case model.CourierTransportTypeOnFoot, model.CourierTransportTypeCar, model.CourierTransportTypeScooter:
		return t, nil
	default:
		return "", ErrInvalidTransportType
	}
}
