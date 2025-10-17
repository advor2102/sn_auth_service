package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) endpoints() {
	s.router.GET("/ping", s.Ping)

	authG := s.router.Group("/auth")
	authG.POST("sign-up", s.SignUp)
}

func (s *Server) Ping(c *gin.Context){
	c.JSON(http.StatusOK, gin.H{
		"ping": "pong",
	})
}