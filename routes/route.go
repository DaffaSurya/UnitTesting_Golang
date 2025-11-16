package routes

import (
	transport "Mango/app/Transport"
	"Mango/app/repository"
	"Mango/app/service"
	"Mango/middleware"

	"github.com/gin-gonic/gin"
)

//    r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

func AuthRoutes(r *gin.RouterGroup, authService *service.AuthService) {
	r.POST("/register", authService.Register)
	r.POST("/login", authService.Login)
}

func AlumniRoutes(r *gin.RouterGroup, alumniService *service.AlumniService) {
	alumni := r.Group("/alumni")
	{
		// 🔹 Semua user yang login bisa melihat daftar alumni
		alumni.GET("/", transport.GetAllAlumniAdapter(alumniService))

		// 🔹 Hanya admin yang bisa menambah, update, dan hapus data alumni
		alumni.POST("/", middleware.RoleMiddleware("admin"), transport.CreateAlumniAdapter(alumniService))
		alumni.PUT("/:id", middleware.RoleMiddleware("admin"), transport.UpdateAlumniAdapter(alumniService))
		alumni.DELETE("/:id", middleware.RoleMiddleware("admin"), transport.DeleteAlumniAdapter(alumniService))

		// 🔹 Detail alumni bisa dilihat siapa saja yang login
		alumni.GET("/:id", transport.GetAlumniByIDAdapter(alumniService))

	}
}

func PekerjaanRoutes(r *gin.RouterGroup, pekerjaanService *service.PekerjaanService) {
	pekerjaan := r.Group("/pekerjaan")
	{
		// 🔹 Semua user bisa melihat pekerjaan
		pekerjaan.GET("/", transport.GetAllPekerjaanAdapter(pekerjaanService))
		pekerjaan.GET("/pekerjaan", transport.GetPekerjaanByAlumniAdapter(pekerjaanService)) // 🔹 route yang kamu maksud

		pekerjaan.GET("/:id", transport.GetPekerjaanByIDAdapter(pekerjaanService)) 

		// 🔹 Hanya admin yang boleh create, update, dan delete pekerjaan
		pekerjaan.POST("/", middleware.RoleMiddleware("admin"), transport.CreatePekerjaanAdapter(pekerjaanService))
		pekerjaan.PUT("/:id", middleware.RoleMiddleware("admin"), transport.UpdatePekerjaanAdapter(pekerjaanService))
		pekerjaan.DELETE("/:id", middleware.RoleMiddleware("admin"), transport.DeletePekerjaanAdapter(pekerjaanService))
	}
}

func FileRoutes(r *gin.RouterGroup, Fileservice *service.FileService, userRepo *repository.UserRepository) {
	File := r.Group("/Unggah")
	{
		File.POST("/photo", middleware.AuthMiddleware(userRepo), Fileservice.UploadPhoto)
		File.POST("/certificate", middleware.AuthMiddleware(userRepo), Fileservice.UploadCertificate)
	}
}
