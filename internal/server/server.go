package server

import (
	"cex/internal/transport/http/handler"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Server struct {
	engine *gin.Engine

	orderHandler *handler.OrderHandler
}

func New(
	orderHandler *handler.OrderHandler,
) *Server {

	router := gin.New()

	server := &Server{
		engine:       router,
		orderHandler: orderHandler,
	}

	server.registerRoutes()

	return server
}
func (s *Server) registerRoutes() {

	s.engine.GET("/", func(ctx *gin.Context) {

		ctx.JSON(http.StatusOK, gin.H{
			"service": "cex-go",
			"status":  "running",
		})

	})
}

func (s *Server) Run(addr string) error {
	return s.engine.Run(addr)
}
