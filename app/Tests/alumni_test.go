package tests

import (
	model "Mango/app/Model"
	service "Mango/app/service"
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MockAlumniRepo struct {
	CreateFunc   func(ctx context.Context, alum *model.Alumni) error
	InsertFunc   func(ctx context.Context, alumni model.Alumni) error
	DeleteFunc   func(ctx context.Context, id primitive.ObjectID) error
	UpdateFunc   func(ctx context.Context, id primitive.ObjectID, alum *model.Alumni) error
	FindByIDFunc func(ctx context.Context, id primitive.ObjectID) (*model.Alumni, error)
	GetAllFunc   func(ctx context.Context) ([]model.Alumni, error)
}

func (m *MockAlumniRepo) Insert(ctx context.Context, alumni model.Alumni) error {
	return m.InsertFunc(ctx, alumni)
}

func (m *MockAlumniRepo) Create(ctx context.Context, alum *model.Alumni) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, alum)
	}
	return nil
}

// Update
func (m *MockAlumniRepo) Update(ctx context.Context, id primitive.ObjectID, alum *model.Alumni) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, id, alum)
	}
	return nil
}

// Delete
func (m *MockAlumniRepo) Delete(ctx context.Context, id primitive.ObjectID) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

// FindByID
func (m *MockAlumniRepo) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Alumni, error) {
	if m.FindByIDFunc != nil {
		return m.FindByIDFunc(ctx, id)
	}
	return nil, nil
}

// GetAllAlumni
func (m *MockAlumniRepo) GetAllAlumni(ctx context.Context) ([]model.Alumni, error) {
	if m.GetAllFunc != nil {
		return m.GetAllFunc(ctx)
	}
	return []model.Alumni{}, nil
}

func TestGetAllAlumniSuccess(t *testing.T) {
	mockRepo := &MockAlumniRepo{
		GetAllFunc: func(ctx context.Context) ([]model.Alumni, error) {
			return []model.Alumni{
				{Nama: "Daffa", Angkatan: 2020},
				{Nama: "Budi", Angkatan: 2019},
			}, nil
		},
	}

	services := service.NewAlumniService(mockRepo)

	result, err := services.GetAllAlumni(context.Background())
	if err != nil {

		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 2 {
		t.Errorf("expected 2 alumni, got %d", len(result))
	}

	if result[0].Nama != "Daffa" {
		t.Errorf("expected first name = Daffa, got %s", result[0].Nama)
	}
}

func TestGetAllAlumniError(t *testing.T) {
	mockRepo := &MockAlumniRepo{
		GetAllFunc: func(ctx context.Context) ([]model.Alumni, error) {
			return nil, errors.New("failed to fetch data")
		},
	}

	services := service.NewAlumniService(mockRepo)

	result, err := services.GetAllAlumni(context.Background())

	// Seharusnya error
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	// Pastikan hasil kosong
	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	// Pastikan pesan error sesuai
	if err.Error() != "failed to fetch data" {
		t.Errorf("expected error 'failed to fetch data', got '%s'", err.Error())
	}
}

// testing unit create alumni
func TestCreateAlumniSuccess(t *testing.T) {
	mockRepo := &MockAlumniRepo{
		CreateFunc: func(ctx context.Context, alumni *model.Alumni) error {
			return nil
		},
	}

	srv := service.NewAlumniService(mockRepo)

	data := model.Alumni{
		Nama:        "Daffa",
		Angkatan:    2020,
		Jurusan:     "Teknik Informatika",
		Tahun_lulus: 2026,
	}

	err := srv.CreateAlumni(context.Background(), data)
	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

// Testing unit create alumni error
func TestCreateAlumniError(t *testing.T) {
	mockRepo := &MockAlumniRepo{
		CreateFunc: func(ctx context.Context, alumni *model.Alumni) error {
			return errors.New("insert failed")
		},
	}

	srv := service.NewAlumniService(mockRepo)

	data := model.Alumni{
		Nama:        "Daffa",
		Angkatan:    2020,
		Jurusan:     "Teknik Informatika",
		Tahun_lulus: 2026,
	}

	err := srv.CreateAlumni(context.Background(), data)
	if err == nil {
		t.Errorf("expected error, got nil")
	}
	if err.Error() != "insert failed" {
		t.Errorf("expected 'insert failed', got '%v'", err)
	}
}

// testing unit id get success
func TestGetAlumniByIDSuccess(t *testing.T) {
	mockRepo := &MockAlumniRepo{
		FindByIDFunc: func(ctx context.Context, id primitive.ObjectID) (*model.Alumni, error) {
			return &model.Alumni{
				Nama:     "Daffa",
				Angkatan: 2020,
			}, nil
		},
	}

	svc := service.NewAlumniService(mockRepo)

	result, err := svc.GetAlumniByID(context.Background(), primitive.NewObjectID().Hex())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Nama != "Daffa" {
		t.Errorf("expected Daffa, got %s", result.Nama)
	}
}

// testing unit id get Error
func TestGetAlumniByIDInvalidID(t *testing.T) {
	mockRepo := &MockAlumniRepo{} // repo tidak dipanggil

	svc := service.NewAlumniService(mockRepo)

	_, err := svc.GetAlumniByID(context.Background(), "invalid_hex")

	if err == nil || err.Error() != "invalid id format" {
		t.Fatalf("expected invalid id error, got %v", err)
	}
}

// testing unit id get Not found
func TestGetAlumniByIDNotFound(t *testing.T) {
	mockRepo := &MockAlumniRepo{
		FindByIDFunc: func(ctx context.Context, id primitive.ObjectID) (*model.Alumni, error) {
			return nil, errors.New("not found")
		},
	}

	svc := service.NewAlumniService(mockRepo)

	_, err := svc.GetAlumniByID(context.Background(), primitive.NewObjectID().Hex())

	if err == nil {
		t.Fatalf("expected not found error, got nil")
	}
}

func TestUpdateAlumniSuccess(t *testing.T) {
	mockRepo := &MockAlumniRepo{
		UpdateFunc: func(ctx context.Context, id primitive.ObjectID, data *model.Alumni) error {
			return nil
		},
	}

	svc := service.NewAlumniService(mockRepo)

	data := &model.Alumni{Nama: "Updated"}

	err := svc.UpdateAlumni(context.Background(), primitive.NewObjectID().Hex(), data)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestUpdateAlumniInvalidID(t *testing.T) {
	mockRepo := &MockAlumniRepo{} // repo tidak dipanggil

	svc := service.NewAlumniService(mockRepo)

	data := &model.Alumni{Nama: "Invalid"}

	err := svc.UpdateAlumni(context.Background(), "invalid_hex", data)

	if err == nil || err.Error() != "invalid id format" {
		t.Fatalf("expected invalid id format error, got %v", err)
	}
}

func TestDeleteAlumniSuccess(t *testing.T) {
	mockRepo := &MockAlumniRepo{
		DeleteFunc: func(ctx context.Context, id primitive.ObjectID) error {
			return nil
		},
	}

	svc := service.NewAlumniService(mockRepo)

	err := svc.DeleteAlumni(context.Background(), primitive.NewObjectID().Hex())
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestDeleteAlumniInvalidID(t *testing.T) {
	mockRepo := &MockAlumniRepo{}

	svc := service.NewAlumniService(mockRepo)

	err := svc.DeleteAlumni(context.Background(), "invalid-id")
	if err == nil || err.Error() != "invalid id format" {
		t.Fatalf("expected invalid id format error, got %v", err)
	}
}
