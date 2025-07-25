package routes

import (
	"hc-api-user-service/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(r *gin.Engine) {
	user := r.Group("/api/user")
	{
		user.POST("/checkEmail", controllers.CheckEmail)
		user.POST("/sendOtp", controllers.SendOtp)
		user.POST("/verifyOtp", controllers.VerifyOtp)
		user.POST("/register", controllers.RegisterUser)
		user.POST("/login", controllers.Login)

		// Project creation endpoint
		user.POST("/project", controllers.CreateProject)
	}
}
