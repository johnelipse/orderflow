package routes

import (
	"github/johnelipse/orderflow/handlers"
	"github/johnelipse/orderflow/handlers/audit"
	"github/johnelipse/orderflow/handlers/catalog"
	notificationhandlers "github/johnelipse/orderflow/handlers/notifications"
	"github/johnelipse/orderflow/handlers/tenants"
	"github/johnelipse/orderflow/midlewares"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	v1 := router.Group("/api/v1")

	{
		v1.GET("/health", handlers.HealthCheck)

		authRoutes := v1.Group("/auth")
		{
			authRoutes.POST("/register", handlers.SignUpWithToken)
			authRoutes.POST("/login", handlers.LoginWithToken)
			authRoutes.POST("/logout", handlers.Logout)
			authRoutes.GET("/me", middlewares.RequireSession, handlers.Me)
		}

		// Legacy aliases kept while the API is being migrated to /auth/*.
		users := v1.Group("/users")
		{
			users.POST("", handlers.SignUpWithToken)
			users.POST("/login", handlers.LoginWithToken)
		}

		tenantRoutes := v1.Group("/tenants")
		tenantRoutes.Use(middlewares.RequireSession)
		{
			tenantRoutes.GET("", tenants.GetAllTenants)
			tenantRoutes.POST("", tenants.CreateTenant)
			tenantRoutes.GET("/:tenantID", tenants.GetTenant)
			tenantRoutes.PATCH("/:tenantID", tenants.UpdateTenant)
			tenantRoutes.GET("/:tenantID/members", tenants.GetTenantMembers)
			tenantRoutes.GET("/:tenantID/invitations", tenants.GetTenantInvitations)
			tenantRoutes.POST("/:tenantID/invitations", tenants.InviteMember)
			tenantRoutes.POST("/:tenantID/invitations/:invitationID/revoke", tenants.RevokeInvitation)
			tenantRoutes.PATCH("/:tenantID/members/:memberID", tenants.UpdateTenantMember)
			tenantRoutes.DELETE("/:tenantID/members/:memberID", tenants.RemoveTenantMember)

			tenantRoutes.GET("/:tenantID/categories", catalog.GetCategories)
			tenantRoutes.POST("/:tenantID/categories", catalog.CreateCategory)
			tenantRoutes.PATCH("/:tenantID/categories/:categoryID", catalog.UpdateCategory)

			tenantRoutes.GET("/:tenantID/products", catalog.GetProducts)
			tenantRoutes.POST("/:tenantID/products", catalog.CreateProduct)
			tenantRoutes.GET("/:tenantID/products/:productID", catalog.GetProduct)
			tenantRoutes.PATCH("/:tenantID/products/:productID", catalog.UpdateProduct)
			tenantRoutes.DELETE("/:tenantID/products/:productID", catalog.ArchiveProduct)

			tenantRoutes.GET("/:tenantID/customers", handlers.ListCustomers)
			tenantRoutes.POST("/:tenantID/customers", handlers.CreateCustomer)
			tenantRoutes.GET("/:tenantID/customers/:customerID", handlers.GetCustomer)
			tenantRoutes.PATCH("/:tenantID/customers/:customerID", handlers.UpdateCustomer)
			tenantRoutes.DELETE("/:tenantID/customers/:customerID", handlers.ArchiveCustomer)
			tenantRoutes.POST("/:tenantID/customers/:customerID/restore", handlers.RestoreCustomer)
			tenantRoutes.GET("/:tenantID/customers/:customerID/orders", handlers.ListCustomerOrders)

			tenantRoutes.GET("/:tenantID/orders", handlers.ListOrders)
			tenantRoutes.POST("/:tenantID/orders", handlers.CreateOrder)
			tenantRoutes.GET("/:tenantID/orders/:orderID", handlers.GetOrder)
			tenantRoutes.PATCH("/:tenantID/orders/:orderID/status", handlers.UpdateOrderStatus)

			tenantRoutes.GET("/:tenantID/inventory", handlers.InventoryList)
			tenantRoutes.GET("/:tenantID/inventory/low-stock", handlers.LowStock)
			tenantRoutes.POST("/:tenantID/inventory/adjustments", handlers.AdjustStock)
			tenantRoutes.GET("/:tenantID/inventory/movements", handlers.MovementHistory)

			tenantRoutes.GET("/:tenantID/analytics/overview", handlers.AnalyticsOverview)
			tenantRoutes.GET("/:tenantID/analytics/sales", handlers.AnalyticsSales)
			tenantRoutes.GET("/:tenantID/analytics/products", handlers.AnalyticsProducts)
			tenantRoutes.GET("/:tenantID/analytics/orders", handlers.AnalyticsOrders)
			tenantRoutes.GET("/:tenantID/analytics/export/sales", handlers.ExportSalesCSV)
			tenantRoutes.GET("/:tenantID/analytics/export/orders", handlers.ExportOrdersCSV)
			tenantRoutes.GET("/:tenantID/analytics/export/products", handlers.ExportProductsCSV)

			tenantRoutes.GET("/:tenantID/audit-logs", audit.GetAuditLogs)

			tenantRoutes.GET("/:tenantID/notifications", notificationhandlers.GetNotifications)
			tenantRoutes.GET("/:tenantID/notifications/unread-count", notificationhandlers.GetUnreadCount)
			tenantRoutes.POST("/:tenantID/notifications/read-all", notificationhandlers.MarkAllNotificationsRead)
			tenantRoutes.POST("/:tenantID/notifications/:notificationID/read", notificationhandlers.MarkNotificationRead)
		}

		invitationRoutes := v1.Group("/invitations")
		invitationRoutes.Use(middlewares.RequireSession)
		{
			invitationRoutes.POST("/accept", tenants.AcceptInvitation)
		}
	}
}
