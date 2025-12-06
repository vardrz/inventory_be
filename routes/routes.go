package routes

import (
	"inventory_be/controllers"
	"inventory_be/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	r *gin.Engine,
	authCtrl *controllers.AuthController,
	gudangCtrl *controllers.GudangController,
	supplierCtrl *controllers.SupplierController,
	jenisCtrl *controllers.JenisController,
	satuanCtrl *controllers.SatuanController,
	productCtrl *controllers.ProductController,
	transactionCtrl *controllers.TransactionController,
) {
	api := r.Group("/api")

	// Public routes (Authentication)
	auth := api.Group("/auth")
	{
		auth.POST("/register", authCtrl.Register)
		auth.POST("/login", authCtrl.Login)
	}

	// Protected routes
	protected := api.Group("")
	protected.Use(middlewares.AuthMiddleware())
	{
		// Gudang routes
		gudang := protected.Group("/gudang")
		{
			gudang.POST("", gudangCtrl.Create)
			gudang.GET("", gudangCtrl.GetAll)
			gudang.GET("/:id", gudangCtrl.GetByID)
			gudang.PUT("/:id", gudangCtrl.Update)
			gudang.DELETE("/:id", gudangCtrl.Delete)
			gudang.POST("/search", gudangCtrl.Search)
		}

		// Supplier routes
		supplier := protected.Group("/supplier")
		{
			supplier.POST("", supplierCtrl.Create)
			supplier.GET("", supplierCtrl.GetAll)
			supplier.GET("/:id", supplierCtrl.GetByID)
			supplier.PUT("/:id", supplierCtrl.Update)
			supplier.DELETE("/:id", supplierCtrl.Delete)
			supplier.POST("/search", supplierCtrl.Search)
		}

		// Jenis routes
		jenis := protected.Group("/jenis")
		{
			jenis.POST("", jenisCtrl.Create)
			jenis.GET("", jenisCtrl.GetAll)
			jenis.GET("/:id", jenisCtrl.GetByID)
			jenis.PUT("/:id", jenisCtrl.Update)
			jenis.DELETE("/:id", jenisCtrl.Delete)
			jenis.POST("/search", jenisCtrl.Search)
		}

		// Satuan routes
		satuan := protected.Group("/satuan")
		{
			satuan.POST("", satuanCtrl.Create)
			satuan.GET("", satuanCtrl.GetAll)
			satuan.GET("/:id", satuanCtrl.GetByID)
			satuan.PUT("/:id", satuanCtrl.Update)
			satuan.DELETE("/:id", satuanCtrl.Delete)
			satuan.POST("/search", satuanCtrl.Search)
		}

		// Product routes
		product := protected.Group("/product")
		{
			product.POST("", productCtrl.Create)
			product.GET("", productCtrl.GetAll)
			product.GET("/:id", productCtrl.GetByID)
			product.PUT("/:id", productCtrl.Update)
			product.DELETE("/:id", productCtrl.Delete)
			product.POST("/search", productCtrl.Search)
		}

		// Transaction routes
		transaction := protected.Group("/transaction")
		{
			transaction.POST("", transactionCtrl.Create)
			transaction.GET("", transactionCtrl.GetAll)
			transaction.GET("/:id", transactionCtrl.GetByID)
			transaction.GET("/product/:productId", transactionCtrl.GetByProductID)
			transaction.POST("/search", transactionCtrl.Search)
			transaction.POST("/export", transactionCtrl.Export)
		}
	}
}
