package courier

import (
	"context"
	"errors"
	"testing"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
	"github.com/golang/mock/gomock"
)

func TestCourierService_Create(t *testing.T) {
	t.Parallel()

	t.Run("success_with_default_transport", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := NewMockcourierRepository(ctrl)
		mockRepo.EXPECT().
			Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, courier *model.Courier) (*model.Courier, error) {
				if courier.TransportType != model.CourierTransportTypeOnFoot {
					t.Fatalf("expected default transport on foot, got %s", courier.TransportType)
				}
				courier.ID = 1
				return courier, nil
			})

		service := NewCourierService(mockRepo)

		created, err := service.Create(context.Background(), model.CourierCreate{
			Name:  "John",
			Phone: "123",
		})

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if created.ID != 1 || created.Status != model.CourierStatusAvailable {
			t.Fatalf("unexpected courier created: %+v", created)
		}
	})

	t.Run("missing_required_arguments", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		service := NewCourierService(NewMockcourierRepository(ctrl))
		if _, err := service.Create(context.Background(), model.CourierCreate{}); !errors.Is(err, ErrArgumentMissing) {
			t.Fatalf("expected ErrArgumentMissing, got %v", err)
		}
	})

	t.Run("invalid_transport", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		service := NewCourierService(NewMockcourierRepository(ctrl))
		_, err := service.Create(context.Background(), model.CourierCreate{
			Name:          "John",
			Phone:         "123",
			TransportType: "plane",
		})
		if !errors.Is(err, ErrInvalidTransportType) {
			t.Fatalf("expected ErrInvalidTransportType, got %v", err)
		}
	})

	t.Run("phone_exists", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockRepo := NewMockcourierRepository(ctrl)
		mockRepo.EXPECT().
			Create(gomock.Any(), gomock.Any()).
			Return(nil, model.ErrPhoneExists)

		service := NewCourierService(mockRepo)
		_, err := service.Create(context.Background(), model.CourierCreate{
			Name:  "John",
			Phone: "123",
		})
		if !errors.Is(err, ErrPhoneExists) {
			t.Fatalf("expected ErrPhoneExists, got %v", err)
		}
	})
}

func TestCourierService_Get(t *testing.T) {
	t.Parallel()

	t.Run("invalid_id", func(t *testing.T) {
		t.Parallel()
		service := NewCourierService(NewMockcourierRepository(gomock.NewController(t)))
		if _, err := service.Get(context.Background(), 0); !errors.Is(err, ErrInvalidId) {
			t.Fatalf("expected ErrInvalidId, got %v", err)
		}
	})

	t.Run("not_found", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockRepo := NewMockcourierRepository(ctrl)
		mockRepo.EXPECT().
			Get(gomock.Any(), 5).
			Return(nil, model.ErrCourierNotFound)

		service := NewCourierService(mockRepo)
		_, err := service.Get(context.Background(), 5)
		if !errors.Is(err, ErrCourierNotFound) {
			t.Fatalf("expected ErrCourierNotFound, got %v", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockRepo := NewMockcourierRepository(ctrl)
		mockRepo.EXPECT().
			Get(gomock.Any(), 2).
			Return(&model.Courier{ID: 2, Name: "Jane"}, nil)

		service := NewCourierService(mockRepo)
		result, err := service.Get(context.Background(), 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.ID != 2 || result.Name != "Jane" {
			t.Fatalf("unexpected result: %+v", result)
		}
	})
}

func TestCourierService_GetAll(t *testing.T) {
	t.Parallel()

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		expectedErr := errors.New("boom")
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockRepo := NewMockcourierRepository(ctrl)
		mockRepo.EXPECT().
			GetAll(gomock.Any()).
			Return(nil, expectedErr)

		service := NewCourierService(mockRepo)

		_, err := service.GetAll(context.Background())
		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected %v, got %v", expectedErr, err)
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockRepo := NewMockcourierRepository(ctrl)
		mockRepo.EXPECT().
			GetAll(gomock.Any()).
			Return([]*model.Courier{{ID: 1}, {ID: 2}}, nil)

		service := NewCourierService(mockRepo)

		list, err := service.GetAll(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(list) != 2 {
			t.Fatalf("unexpected length: %d", len(list))
		}
	})
}

func TestCourierService_Update(t *testing.T) {
	t.Parallel()

	t.Run("invalid_id", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		service := NewCourierService(NewMockcourierRepository(ctrl))
		_, err := service.Update(context.Background(), model.CourierUpdate{ID: 0})
		if !errors.Is(err, ErrInvalidId) {
			t.Fatalf("expected ErrInvalidId, got %v", err)
		}
	})

	t.Run("invalid_transport", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		service := NewCourierService(NewMockcourierRepository(ctrl))
		_, err := service.Update(context.Background(), model.CourierUpdate{
			ID:            1,
			TransportType: "plane",
		})
		if !errors.Is(err, ErrInvalidTransportType) {
			t.Fatalf("expected ErrInvalidTransportType, got %v", err)
		}
	})

	t.Run("not_found", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockRepo := NewMockcourierRepository(ctrl)
		mockRepo.EXPECT().
			Update(gomock.Any(), gomock.Any()).
			Return(nil, model.ErrCourierNotFound)

		service := NewCourierService(mockRepo)
		_, err := service.Update(context.Background(), model.CourierUpdate{
			ID: 1,
		})
		if !errors.Is(err, ErrCourierNotFound) {
			t.Fatalf("expected ErrCourierNotFound, got %v", err)
		}
	})

	t.Run("phone_exists", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockRepo := NewMockcourierRepository(ctrl)
		mockRepo.EXPECT().
			Update(gomock.Any(), gomock.Any()).
			Return(nil, model.ErrPhoneExists)

		service := NewCourierService(mockRepo)
		_, err := service.Update(context.Background(), model.CourierUpdate{
			ID: 1,
		})
		if !errors.Is(err, ErrPhoneExists) {
			t.Fatalf("expected ErrPhoneExists, got %v", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockRepo := NewMockcourierRepository(ctrl)
		mockRepo.EXPECT().
			Update(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, courier *model.Courier) (*model.Courier, error) {
				if courier.TransportType != model.CourierTransportTypeCar {
					t.Fatalf("expected normalized transport type")
				}
				return courier, nil
			})

		service := NewCourierService(mockRepo)
		result, err := service.Update(context.Background(), model.CourierUpdate{
			ID:            2,
			Name:          "John",
			Phone:         "456",
			Status:        model.CourierStatusPaused,
			TransportType: model.CourierTransportTypeCar,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.ID != 2 || result.Status != model.CourierStatusPaused {
			t.Fatalf("unexpected result: %+v", result)
		}
	})
}
