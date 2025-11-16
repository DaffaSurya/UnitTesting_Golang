package service

import (
	model "Mango/app/Model"
	"context"
	"errors"

	// "net/http"
	"time"

	// "github.com/gin-gonic/gin"
	// "go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	// "go.mongodb.org/mongo-driver/mongo"
)

type PekerjaanRepo interface {
	Create(ctx context.Context, p *model.Pekerjaan) error
	GetAllPekerjaan(ctx context.Context) ([]model.Pekerjaan, error)
	FindByAlumniID(ctx context.Context, alumniID primitive.ObjectID)([]model.Pekerjaan, error)
	FindByID(ctx context.Context, id primitive.ObjectID)(*model.Pekerjaan, error)
	Update(ctx context.Context, id primitive.ObjectID, update bson.M) error
	Delete(ctx context.Context, id primitive.ObjectID) error
}

type PekerjaanService struct {
	Repo PekerjaanRepo
}

func NewPekerjaanService(repo PekerjaanRepo) *PekerjaanService {
	return &PekerjaanService{Repo: repo}
}

// @Summary Create new Pekerjaan
// @Description Menambahkan data pekerjaan  baru ke database table pekerjaan alumni
// @Tags Pekerjaan
// @Accept json
// @Produce json
// @Param data body model.Pekerjaan true "Data Pekerjaan"
// @Success 201 {object} model.Pekerjaan
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/pekerjaan [post]
func (s *PekerjaanService) CreatePekerjaan(
	ctx context.Context,
	alumniID string,
	req model.Pekerjaan,
) (*model.Pekerjaan, error) {

	// Validasi ID
	objID, err := primitive.ObjectIDFromHex(alumniID)
	if err != nil {
		return nil, errors.New("invalid alumni id format")
	}

	// Mapping
	pekerjaan := model.Pekerjaan{
		AlumniID:        objID,
		Nama_perusahaan: req.Nama_perusahaan,
		Posisi_jabatan:  req.Posisi_jabatan,
		Bidang_Industri: req.Bidang_Industri,
		Gaji_range:      req.Gaji_range,
		Lokasi_kerja:    req.Lokasi_kerja,
		Tanggal_Kerja:   int64(req.Tanggal_Kerja),
		Tanggal_selesai: int64(req.Tanggal_selesai),
	}

	// DB Call
	ctxTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := s.Repo.Create(ctxTimeout, &pekerjaan); err != nil {
		return nil, err
	}

	return &pekerjaan, nil
}

// @Summary Get all pekerjaan
// @Description Mengambil semua data pekerjaan dari database table pekerjaan alumni
// @Tags Pekerjaan
// @Produce json
// @Success 200 {array} model.Pekerjaan
// @Failure 500 {object} map[string]string
// @Router /api/pekerjaan [get]
func (s *PekerjaanService) GetAllPekerjaan(ctx context.Context) ([]model.Pekerjaan, error) {
	return s.Repo.GetAllPekerjaan(ctx)
}

// @Summary Get Pekerjan by alumni
// @Description Mengambil data Pekerjaan berdasarkan alumni
// @Tags pekerjaan
// @Produce json
// @Param id path string true "pekerjaan alumni"
// @Success 200 {object} model.Pekerjaan
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/pekerjaan/{alumni_id} [get]
func (s *PekerjaanService) FindByAlumniID(ctx context.Context, alumniID primitive.ObjectID) ([]model.Pekerjaan, error) {
    return s.Repo.FindByAlumniID(ctx, alumniID)
}

// @Summary Get Pekerjan by ID
// @Description Mengambil data Pekerjaan berdasarkan ID
// @Tags pekerjaan
// @Produce json
// @Param id path string true "pekerjaan ID"
// @Success 200 {object} model.Pekerjaan
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/pekerjaan/{id} [get]
// SERVICE
func (s *PekerjaanService) GetPekerjaanByID(ctx context.Context, id string) (*model.Pekerjaan, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid id format")
	}

	result, err := s.Repo.FindByID(ctx, objID)
	if err != nil {
		return nil, err // error akan ditangani adapter
	}

	return result, nil
}

// func (s *PekerjaanService) GetPekerjaanByID(c *gin.Context) {
// 	idParam := c.Param("id")

// 	// Convert ID dari string ke ObjectID MongoDB
// 	objID, err := primitive.ObjectIDFromHex(idParam)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
// 		return
// 	}

// 	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
// 	defer cancel()

// 	pekerjaan, err := s.Repo.FindByID(ctx, objID)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			c.JSON(http.StatusNotFound, gin.H{"error": "Pekerjaan not found"})
// 			return
// 		}
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch pekerjaan"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, pekerjaan)
// }

// @Summary Update pekerjaan
// @Description Memperbarui data pekerjaan berdasarkan ID
// @Tags Pekerjaan
// @Accept json
// @Produce json
// @Param id path string true "Pekerjaan ID"
// @Param data body model.Pekerjaan true "Data Pekerjaan"
// @Success 200 {object} model.Pekerjaan
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/Pekerjaan/{id} [put]
// SERVICE LAYER
func (s *PekerjaanService) UpdatePekerjaan(
	ctx context.Context,
	id string,
	updateData model.Pekerjaan,
) error {

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid pekerjaan id")
	}

	update := bson.M{}

	if updateData.Nama_perusahaan != "" {
		update["nama_perusahaan"] = updateData.Nama_perusahaan
	}
	if updateData.Posisi_jabatan != "" {
		update["posisi_jabatan"] = updateData.Posisi_jabatan
	}

	if len(update) == 0 {
		return errors.New("no fields to update")
	}

	return s.Repo.Update(ctx, objID, update)
}


// @Summary Delete Pekerjaan
// @Description Menghapus data Pekerjaan berdasarkan ID
// @Tags Pekerjaan
// @Produce json
// @Param id path string true "Pekerjaan ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/Pekerjaan/{id} [delete]
// ✅ Delete pekerjaan
// SERVICE
func (s *PekerjaanService) DeletePekerjaan(ctx context.Context, id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid pekerjaan id")
	}

	return s.Repo.Delete(ctx, objID)
}

