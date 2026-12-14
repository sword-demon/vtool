package main

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sword-demon/vtool/pkg/ioc"
)

type greetingService struct {
	message string
}

type greetingHandler struct {
	service *greetingService
}

type requestMarker gin.HandlerFunc

func newGreetingService() *greetingService {
	return &greetingService{message: "hello from ioc"}
}

func newGreetingHandler(service *greetingService) *greetingHandler {
	return &greetingHandler{service: service}
}

func newRequestMarker(service *greetingService) requestMarker {
	return requestMarker(func(context *gin.Context) {
		context.Header("X-Service", service.message)
		context.Next()
	})
}

func newHTTPHandler(handler *greetingHandler) gin.HandlerFunc {
	return func(context *gin.Context) {
		context.String(http.StatusOK, handler.service.message)
	}
}

func newRouter() (*gin.Engine, error) {
	container := ioc.New()
	if err := container.Provide(newGreetingService); err != nil {
		return nil, err
	}
	if err := container.Provide(newGreetingHandler); err != nil {
		return nil, err
	}
	if err := container.Provide(newRequestMarker); err != nil {
		return nil, err
	}
	if err := container.Provide(newHTTPHandler); err != nil {
		return nil, err
	}

	middleware, err := ioc.Resolve[requestMarker](container)
	if err != nil {
		return nil, err
	}
	handler, err := ioc.Resolve[gin.HandlerFunc](container)
	if err != nil {
		return nil, err
	}

	router := gin.New()
	router.Use(gin.HandlerFunc(middleware))
	router.GET("/hello", handler)
	return router, nil
}

func main() {
	router, err := newRouter()
	if err != nil {
		panic(err)
	}
	if err := router.Run(":8080"); err != nil {
		panic(err)
	}
}
