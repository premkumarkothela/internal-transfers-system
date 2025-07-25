package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	//  Serve HTML/JS/CSS from current folder
	r.Static("/", "./")

	//  Do NOT add any r.GET("/index.html") or r.GET("/") routes

	r.Run(":3003")
}
