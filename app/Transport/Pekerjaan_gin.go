package transport

import (
	model "Mango/app/Model"
	"Mango/app/service"
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)


func CreatePekerjaanAdapter(svc *service.PekerjaanService) gin.HandlerFunc {

	return func(c *gin.Context) {

		// Ambil alumni_id dari context middleware
		alumniID := c.MustGet("alumni_id").(primitive.ObjectID).Hex()

		var req model.Pekerjaan
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, err := svc.CreatePekerjaan(c.Request.Context(), alumniID, req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create pekerjaan"})
			return
		}

		c.JSON(http.StatusCreated, result)
	}
}

func GetAllPekerjaanAdapter(svc *service.PekerjaanService) gin.HandlerFunc {
	return func(c *gin.Context) {

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		results, err := svc.GetAllPekerjaan(ctx)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch pekerjaan"})
			return
		}

		c.JSON(http.StatusOK, results)
	}
}

func GetPekerjaanByAlumniAdapter(svc *service.PekerjaanService) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Ambil "user" dari context
		userVal, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found in context"})
			return
		}

		user := userVal.(*model.User)
		alumniID := user.ID

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		pekerjaan, err := svc.FindByAlumniID(ctx, alumniID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch pekerjaan"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Data pekerjaan berhasil diambil",
			"data":    pekerjaan,
		})
	}
}

// ADAPTER LAYER
func UpdatePekerjaanAdapter(svc *service.PekerjaanService) gin.HandlerFunc {
	return func(c *gin.Context) {

		id := c.Param("id")

		var req model.Pekerjaan
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		err := svc.UpdatePekerjaan(ctx, id, req)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "pekerjaan updated"})
	}
}

// Adapter Layer
func DeletePekerjaanAdapter(svc *service.PekerjaanService) gin.HandlerFunc {
	return func(c *gin.Context) {

		id := c.Param("id")

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		// panggil service
		err := svc.DeletePekerjaan(ctx, id)
		if err != nil {
			if err.Error() == "invalid pekerjaan id" {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete pekerjaan"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "pekerjaan deleted"})
	}
}

func GetPekerjaanByIDAdapter(svc *service.PekerjaanService) gin.HandlerFunc {
	return func(c *gin.Context) {

		id := c.Param("id")

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		result, err := svc.GetPekerjaanByID(ctx, id)
		if err != nil {
			switch err.Error() {
			case "invalid id format":
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			case "mongo: no documents in result":
				c.JSON(http.StatusNotFound, gin.H{"error": "Pekerjaan not found"})
				return
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch pekerjaan"})
				return
			}
		}

		c.JSON(http.StatusOK, result)
	}
}
