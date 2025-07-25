package controllers

import (
	"fmt"
	"hc-api-user-service/services"
	models "hc-commons/user_model"
	httpUtils "hc-utilities/errorUtil"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {

	lang := c.DefaultQuery("lang", "en")
	var loginReq models.LoginRequest
	if err := c.ShouldBindJSON(&loginReq); err != nil {
		httpUtils.SendError(c, http.StatusBadRequest, "E0008", lang) // Invalid input
		return
	}
	authService := services.NewAuthService()
	loginResp, err := authService.Login(loginReq)
	if err != nil {
		fmt.Println(err)
		httpUtils.SendError(c, http.StatusUnauthorized, "E0007", lang) // Login failed
		return
	}

	httpUtils.SendSuccess(c, loginResp, "S0002", lang)
}
