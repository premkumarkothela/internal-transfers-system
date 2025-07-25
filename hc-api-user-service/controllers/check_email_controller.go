package controllers

import (
	"fmt"
	"net/http"
	"time"

	"hc-api-user-service/services"
	models "hc-commons/user_model"
	httpUtils "hc-utilities/errorUtil"

	httpRL "hc-utilities/ratelimiter"

	"github.com/gin-gonic/gin"
)

func CheckEmail(c *gin.Context) {

	lang := c.DefaultQuery("lang", "en")
	ctx := c.Request.Context()
	var input models.CheckEmailRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		//c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid email format"})
		httpUtils.SendError(c, http.StatusBadRequest, "E0001", lang)
		return
	}

	ip := c.ClientIP()
	fmt.Print("%d : IP ADRESS", ip)

	//  Rate limit by IP
	allowedIP, _, err := httpRL.CheckRateLimit(ctx, "rate:ip:"+ip, 200, 5*time.Minute)
	if err != nil || !allowedIP {
		//c.JSON(http.StatusTooManyRequests, gin.H{"error": fmt.Sprintf("Too many requests from your IP. Try after %s", ttlIP)})
		httpUtils.SendError(c, http.StatusTooManyRequests, "E0003", lang)
		return
	}

	//  Rate limit by Email
	allowedEmail, _, err := httpRL.CheckRateLimit(ctx, "rate:email:"+input.Email, 10, 5*time.Minute)
	if err != nil || !allowedEmail {
		//c.JSON(http.StatusTooManyRequests, gin.H{"error": fmt.Sprintf("Too many attempts for this email. Try after %s", ttlEmail)})
		httpUtils.SendError(c, http.StatusTooManyRequests, "E0003", lang)
		return
	}

	userService := services.NewUserService()

	// 🔍 Call service to check email existence
	response, err := userService.CheckEmailExist(input.Email)
	if err != nil {
		httpUtils.SendError(c, http.StatusBadRequest, "E0001", lang)
		return
	}

	httpUtils.SendSuccess(c, response, "S0001", lang)
	//return
}
