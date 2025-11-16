package transport

import (
	model "Mango/app/Model"
	"Mango/app/service"
	"context"
	"time"

	"github.com/gin-gonic/gin"
)

func GetAllAlumniAdapter(service *service.AlumniService) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		alumni, err := service.GetAllAlumni(ctx)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, alumni)
	}
}

func CreateAlumniAdapter(service *service.AlumniService) gin.HandlerFunc {
	{
		return func(c *gin.Context) {
			var alum model.Alumni

			if err := c.ShouldBindJSON(&alum); err != nil {
				c.JSON(400, gin.H{"error": "Invalid input"})
				return
			}
			ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
			defer cancel()
			if err := service.CreateAlumni(ctx, alum); err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			c.JSON(201, gin.H{"message": "Data alumni berhasil ditambahkan", "data": alum})
		}
	}
}

func GetAlumniByIDAdapter(service *service.AlumniService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		alumni, err := service.GetAlumniByID(ctx, id)
		if err != nil {
			if err.Error() == "invalid id format" {
				c.JSON(400, gin.H{"error": "Invalid ID format"})
				return
			}

			c.JSON(404, gin.H{"error": "Alumni not found"})
			return
		}

		c.JSON(200, alumni)
	}
}

// Adapter Layer (Handler)
func UpdateAlumniAdapter(service *service.AlumniService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var updatedData model.Alumni
		if err := c.ShouldBindJSON(&updatedData); err != nil {
			c.JSON(400, gin.H{"error": "Invalid input"})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		err := service.UpdateAlumni(ctx, id, &updatedData)
		if err != nil {
			if err.Error() == "invalid id format" {
				c.JSON(400, gin.H{"error": "Invalid ID format"})
				return
			}

			c.JSON(500, gin.H{"error": "Failed to update alumni"})
			return
		}

		c.JSON(200, gin.H{
			"message": "Data alumni berhasil diperbarui",
			"data":    updatedData,
		})
	}
}

// Adapter Layer
func DeleteAlumniAdapter(svc *service.AlumniService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		// Panggil service
		err := svc.DeleteAlumni(ctx, id)
		if err != nil {
			if err.Error() == "invalid id format" {
				c.JSON(400, gin.H{"error": "Invalid ID format"})
				return
			}
			c.JSON(500, gin.H{"error": "Failed to delete alumni"})
			return
		}

		c.JSON(200, gin.H{"message": "Alumni deleted successfully"})
	}
}
