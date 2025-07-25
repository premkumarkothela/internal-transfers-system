package controllers

import (
	"net/http"

	"hc-api-user-service/services"
	models "hc-commons/user_model"
	httpUtils "hc-utilities/errorUtil"

	"github.com/gin-gonic/gin"
)

func SendOtp(c *gin.Context) {
	lang := c.DefaultQuery("lang", "en")

	var input models.OtpRaiseRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		httpUtils.SendError(c, http.StatusBadRequest, "E0001", "Invalid email format")
		return
	}

	// ✅ Call the service layer to send OTP
	userService := services.NewOtpService()
	err := userService.GenerateAndSendOtp(input.Email)
	if err != nil {
		httpUtils.SendError(c, http.StatusInternalServerError, "E0002", "Failed to send OTP")
		//httpUtils.SendError(c, http.StatusBadRequest, "E0001", lang)
		return
	}
	httpUtils.SendSuccess(c, nil, "S0002", lang)
	//return
}

//----------------------

func VerifyOtp(c *gin.Context) {
	lang := c.DefaultQuery("lang", "en")

	var req models.VerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpUtils.SendError(c, http.StatusBadRequest, "E1001", "Invalid Data")
		return
	}

	service := services.NewOtpService()
	valid, err := service.VerifyOtp(req.Email, req.Otp)
	if err != nil || !valid {
		httpUtils.SendError(c, http.StatusBadRequest, "E1005", "Failed to verify OTP")
		return
	}

	httpUtils.SendSuccess(c, nil, "S0003", lang)

}
