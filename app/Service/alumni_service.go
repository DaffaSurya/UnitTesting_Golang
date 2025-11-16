package service

import (
	model "Mango/app/Model"
	"Mango/app/repository"
	"context"
	"errors"
	// "net/http"
	// "time"

	// "github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
	// "go.mongodb.org/mongo-driver/bson"
)

type AlumniService struct {
	repo repository.AlumniRepository
}

func NewAlumniService(r repository.AlumniRepository) *AlumniService {
	return &AlumniService{repo: r}
}

// @Summary Get all alumni
// @Description Mengambil semua data alumni dari database
// @Tags Alumni
// @Produce json
// @Success 200 {array} model.Alumni
// @Failure 500 {object} map[string]string
// @Router /alumni [get]

func (s *AlumniService) GetAllAlumni(ctx context.Context) ([]model.Alumni, error) {
	return s.repo.GetAllAlumni(ctx)
}

// @Summary Create new alumni
// @Description Menambahkan data alumni baru ke database
// @Tags Alumni
// @Accept json
// @Produce json
// @Param data body model.Alumni true "Data Alumni"
// @Success 201 {object} model.Alumni
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /alumni [post]

func (s *AlumniService) CreateAlumni(ctx context.Context, alumni model.Alumni) error {
	if alumni.Nama == "" {
		return errors.New("nama tidak boleh kosong")
	}
	return s.repo.Create(ctx, &alumni)
}

// @Summary Get alumni by ID
// @Description Mengambil data alumni berdasarkan ID
// @Tags Alumni
// @Produce json
// @Param id path string true "Alumni ID"
// @Success 200 {object} model.Alumni
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /alumni/{id} [get]

// Service Layer
func (s *AlumniService) GetAlumniByID(ctx context.Context, id string) (*model.Alumni, error) {
	// cek format ObjectID
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid id format")
	}

	// ambil data dari repo
	alumni, err := s.repo.FindByID(ctx, objID)
	if err != nil {
		return nil, err // bisa alumni not found
	}

	return alumni, nil
}

// @Summary Update alumni
// @Description Memperbarui data alumni berdasarkan ID
// @Tags Alumni
// @Accept json
// @Produce json
// @Param id path string true "Alumni ID"
// @Param data body model.Alumni true "Data Alumni"
// @Success 200 {object} model.Alumni
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /alumni/{id} [put]

// Service Layer
func (s *AlumniService) UpdateAlumni(ctx context.Context, id string, data *model.Alumni) error {
	// Validasi ID
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid id format")
	}

	// Panggil repository
	if err := s.repo.Update(ctx, objID, data); err != nil {
		return err
	}

	return nil
}

// 🟢 Delete alumni
// func (s *AlumniService) DeleteAlumni(c *gin.Context) {
// 	id := c.Param("id")
// 	objID, err := primitive.ObjectIDFromHex(id)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
// 		return
// 	}

// 	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
// 	defer cancel()

// 	// Delete pakai DeleteOne (karena repo kamu belum punya delete, bisa ditambah)
// 	// _, err = s.repo.Col.DeleteOne(ctx, bson.M{"_id": objID})
// 	err = s.repo.Delete(ctx, objID)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete alumni"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"message": "Alumni deleted successfully"})
// }
// Service Layer
func (s *AlumniService) DeleteAlumni(ctx context.Context, id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid id format")
	}

	return s.repo.Delete(ctx, objID)
}

