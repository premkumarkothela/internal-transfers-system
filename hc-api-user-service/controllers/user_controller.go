package controllers

import (
	"net/http"

	"hc-api-user-service/services"
	models "hc-commons/user_model"
	httpUtils "hc-utilities/errorUtil"

	"github.com/gin-gonic/gin"
)

func RegisterUser(c *gin.Context) {

	lang := c.DefaultQuery("lang", "en")
	var input models.RegisterUserInput

	if err := c.ShouldBindJSON(&input); err != nil {
		httpUtils.SendError(c, http.StatusBadRequest, "E0001", "en")
		return
	}
	//  Call the service layer to send OTP
	userService := services.NewUserService()
	err, _ := userService.Register(input)
	if err != nil {
		httpUtils.SendError(c, http.StatusInternalServerError, "E0002", err.Error())
		return
	}

	httpUtils.SendSuccess(c, "S0001", "User registered successfully", lang)
}
