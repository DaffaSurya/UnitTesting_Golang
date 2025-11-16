package tests

import (
	model "Mango/app/Model"
	service "Mango/app/service"
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// type MockPekerjaanRepo struct {
// 	CreateFunc   func(ctx context.Context, p *model.Pekerjaan) error

// // 	FindByIDFunc func(ctx context.Context, id primitive.ObjectID) (*model.Pekerjaan, error)

// // 	DeleteFunc   func(ctx context.Context, id primitive.ObjectID) error
// // }
// }
type MockPekerjaanRepo struct {
	CreateFunc         func(ctx context.Context, p *model.Pekerjaan) error
	GetAllFunc         func(ctx context.Context) ([]model.Pekerjaan, error)
	FindByAlumniIDFunc func(ctx context.Context, alumniID primitive.ObjectID) ([]model.Pekerjaan, error)
	UpdateFunc         func(ctx context.Context, id primitive.ObjectID, update bson.M) error
	DeleteFunc         func(ctx context.Context, id primitive.ObjectID) error
	FindByIDFunc       func(ctx context.Context, id primitive.ObjectID) (*model.Pekerjaan, error)
}

func (m MockPekerjaanRepo) Create(ctx context.Context, p *model.Pekerjaan) error {
	return m.CreateFunc(ctx, p)
}

func (m *MockPekerjaanRepo) GetAllPekerjaan(ctx context.Context) ([]model.Pekerjaan, error) {
	return m.GetAllFunc(ctx)
}

func (m *MockPekerjaanRepo) FindByAlumniID(ctx context.Context, alumniID primitive.ObjectID) ([]model.Pekerjaan, error) {
	return m.FindByAlumniIDFunc(ctx, alumniID)
}

func (m *MockPekerjaanRepo) Delete(ctx context.Context, id primitive.ObjectID) error {
	return m.DeleteFunc(ctx, id)
}

func (m *MockPekerjaanRepo) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Pekerjaan, error) {
	return m.FindByIDFunc(ctx, id)
}
func (m *MockPekerjaanRepo) Update(ctx context.Context, id primitive.ObjectID, update bson.M) error {
	return m.UpdateFunc(ctx, id, update)
}

func TestCreatePekerjaanSuccess(t *testing.T) {
	mockRepo := &MockPekerjaanRepo{
		CreateFunc: func(ctx context.Context, p *model.Pekerjaan) error {
			return nil
		},
	}

	svc := service.NewPekerjaanService(mockRepo)

	req := model.Pekerjaan{
		Nama_perusahaan: "Google",
		Posisi_jabatan:  "Engineer",
		Bidang_Industri: "Tech",
		Lokasi_kerja:    "USA",
		Tanggal_Kerja:   2023,
	}

	result, err := svc.CreatePekerjaan(context.Background(), primitive.NewObjectID().Hex(), req)

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if result.Nama_perusahaan != "Google" {
		t.Errorf("expected Google, got %s", result.Nama_perusahaan)
	}
}

func TestCreatePekerjaanInvalidID(t *testing.T) {

	svc := service.NewPekerjaanService(&MockPekerjaanRepo{})

	req := model.Pekerjaan{}

	_, err := svc.CreatePekerjaan(context.Background(), "invalid_hex", req)

	if err == nil || err.Error() != "invalid alumni id format" {
		t.Fatalf("expected invalid id format, got %v", err)
	}
}

func TestCreatePekerjaanError(t *testing.T) {
	mockRepo := &MockPekerjaanRepo{
		CreateFunc: func(ctx context.Context, p *model.Pekerjaan) error {
			return errors.New("insert failed")
		},
	}

	svc := service.NewPekerjaanService(mockRepo)

	req := model.Pekerjaan{}

	_, err := svc.CreatePekerjaan(context.Background(), primitive.NewObjectID().Hex(), req)

	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestGetAllPekerjaanSuccess(t *testing.T) {
	mockRepo := &MockPekerjaanRepo{
		GetAllFunc: func(ctx context.Context) ([]model.Pekerjaan, error) {
			return []model.Pekerjaan{
				{Nama_perusahaan: "Google", Posisi_jabatan: "Engineer"},
				{Nama_perusahaan: "Tokopedia", Posisi_jabatan: "Backend"},
			}, nil
		},
	}

	services := service.NewPekerjaanService(mockRepo)

	result, err := services.GetAllPekerjaan(context.Background())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(result) != 2 {
		t.Errorf("expected 2 jobs, got %d", len(result))
	}
}

func TestGetPekerjaanByAlumniSuccess(t *testing.T) {
	mockRepo := &MockPekerjaanRepo{
		FindByAlumniIDFunc: func(ctx context.Context, id primitive.ObjectID) ([]model.Pekerjaan, error) {
			return []model.Pekerjaan{
				{Nama_perusahaan: "Google"},
				{Nama_perusahaan: "Microsoft"},
			}, nil
		},
	}

	svc := service.NewPekerjaanService(mockRepo)

	alumniID := primitive.NewObjectID()

	results, err := svc.FindByAlumniID(context.Background(), alumniID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("expected 2 pekerjaan, got %d", len(results))
	}

	if results[0].Nama_perusahaan != "Google" {
		t.Errorf("expected Google, got %s", results[0].Nama_perusahaan)
	}
}

func TestGetPekerjaanByAlumniError(t *testing.T) {
	mockRepo := &MockPekerjaanRepo{
		FindByAlumniIDFunc: func(ctx context.Context, id primitive.ObjectID) ([]model.Pekerjaan, error) {
			return nil, errors.New("database error")
		},
	}

	svc := service.NewPekerjaanService(mockRepo)

	_, err := svc.FindByAlumniID(context.Background(), primitive.NewObjectID())

	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if err.Error() != "database error" {
		t.Errorf("expected 'database error', got %v", err)
	}
}

// testing unit update pekerjaan ketika success
func TestUpdatePekerjaanSuccess(t *testing.T) {

	mockRepo := &MockPekerjaanRepo{
		UpdateFunc: func(ctx context.Context, id primitive.ObjectID, update bson.M) error {
			// return nil → berhasil
			return nil
		},
	}

	svc := service.NewPekerjaanService(mockRepo)

	req := model.Pekerjaan{
		Nama_perusahaan: "Google",
		Posisi_jabatan:  "Engineer",
		Bidang_Industri: "Teknik",
	}

	id := primitive.NewObjectID().Hex()

	err := svc.UpdatePekerjaan(context.Background(), id, req)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

// testing unit update pekerjaan ketika invalid ID
func TestUpdatePekerjaanInvalidID(t *testing.T) {

	mockRepo := &MockPekerjaanRepo{}

	svc := service.NewPekerjaanService(mockRepo)

	req := model.Pekerjaan{
		Nama_perusahaan: "Google",
	}

	err := svc.UpdatePekerjaan(context.Background(), "INVALID_ID", req)

	if err == nil {
		t.Fatalf("expected error for invalid id, got nil")
	}
}

// testing unit update pekerjaan ketika repo error
func TestUpdatePekerjaanRepoError(t *testing.T) {

	mockRepo := &MockPekerjaanRepo{
		UpdateFunc: func(ctx context.Context, id primitive.ObjectID, update bson.M) error {
			return errors.New("db error")
		},
	}

	svc := service.NewPekerjaanService(mockRepo)

	req := model.Pekerjaan{
		Nama_perusahaan: "Google",
		Posisi_jabatan:  "Direktur",
	}

	id := primitive.NewObjectID().Hex()

	err := svc.UpdatePekerjaan(context.Background(), id, req)

	if err == nil {
		t.Fatalf("expected db error, got nil")
	}
}

// Testing Unit Delete ketika success
func TestDeletePekerjaanSuccess(t *testing.T) {
	mockRepo := &MockPekerjaanRepo{
		DeleteFunc: func(ctx context.Context, id primitive.ObjectID) error {
			return nil
		},
	}

	svc := service.NewPekerjaanService(mockRepo)

	err := svc.DeletePekerjaan(context.Background(), primitive.NewObjectID().Hex())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

// testing unit Delete ketika invalidID
func TestDeletePekerjaanInvalidID(t *testing.T) {
	mockRepo := &MockPekerjaanRepo{}

	svc := service.NewPekerjaanService(mockRepo)

	err := svc.DeletePekerjaan(context.Background(), "INVALID-ID")

	if err == nil {
		t.Fatalf("expected invalid ID error, got nil")
	}
}

// testing unit Delete ketika repo error
func TestDeletePekerjaanRepoError(t *testing.T) {
	mockRepo := &MockPekerjaanRepo{
		DeleteFunc: func(ctx context.Context, id primitive.ObjectID) error {
			return errors.New("db error")
		},
	}

	svc := service.NewPekerjaanService(mockRepo)

	err := svc.DeletePekerjaan(context.Background(), primitive.NewObjectID().Hex())

	if err == nil {
		t.Fatalf("expected repo error, got nil")
	}
}

// testing unit Delete ketika Get pekerjaan id success
func TestGetPekerjaanByIDSuccess(t *testing.T) {
	mockRepo := &MockPekerjaanRepo{
		FindByIDFunc: func(ctx context.Context, id primitive.ObjectID) (*model.Pekerjaan, error) {
			return &model.Pekerjaan{Nama_perusahaan: "Google"}, nil
		},
	}

	svc := service.NewPekerjaanService(mockRepo)

	res, err := svc.GetPekerjaanByID(context.Background(), primitive.NewObjectID().Hex())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if res.Nama_perusahaan != "Google" {
		t.Errorf("expected Google, got %s", res.Nama_perusahaan)
	}
}

// testing unit Delete ketika Get pekerjaan mengalami invalid ID
func TestGetPekerjaanByIDInvalidID(t *testing.T) {
	mockRepo := &MockPekerjaanRepo{}

	svc := service.NewPekerjaanService(mockRepo)

	_, err := svc.GetPekerjaanByID(context.Background(), "INVALID")

	if err == nil || err.Error() != "invalid id format" {
		t.Fatalf("expected invalid id format error, got %v", err)
	}
}

// testing unit Delete ketika Get pekerjaan tidak mendapatkan ID yang dicari
func TestGetPekerjaanByIDNotFound(t *testing.T) {
	mockRepo := &MockPekerjaanRepo{
		FindByIDFunc: func(ctx context.Context, id primitive.ObjectID) (*model.Pekerjaan, error) {
			return nil, mongo.ErrNoDocuments
		},
	}

	svc := service.NewPekerjaanService(mockRepo)

	_, err := svc.GetPekerjaanByID(context.Background(), primitive.NewObjectID().Hex())

	if err == nil {
		t.Fatalf("expected not found error, got nil")
	}
}
