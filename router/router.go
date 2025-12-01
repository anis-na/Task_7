package router

import (
	"TASK/controllers"
	"TASK/middleware"
	"log"

	"github.com/gin-gonic/gin"
)

type Router struct {
	Router     *gin.Engine
	controller *controllers.Controller
}

func New_router() *Router {

	controller := controllers.New_controller()
	if controller == nil {
		log.Fatal("Failed to initialize controller - check MongoDB connection")
	}
	return &Router{gin.Default(), controller}
}

func (router *Router) Start(host string) {
	defer router.controller.Task_serv.Disconnect1()
	defer router.controller.User_serv.Disconnect2()
	router.Router.POST("/register", router.controller.Handle_Register)
	router.Router.POST("/login", router.controller.Handle_Login)

	usreGroup := router.Router.Group("/tasks")
	usreGroup.Use(middleware.UserAuthMiddleWare())
	{
		usreGroup.GET("", router.controller.Handle_GetAllTasks)
		usreGroup.GET("/:id", router.controller.Handle_GetTask)
	}
	adminGroup := router.Router.Group("/tasks")
	adminGroup.Use(middleware.AdminAuthMiddleWare())
	{
		adminGroup.POST("", router.controller.Handle_AddTask)
		adminGroup.PUT("/:id", router.controller.Handle_UPdateTask)
		adminGroup.DELETE("/:id", router.controller.Handle_DeleteTask)
	}
	adminUserRoutes := router.Router.Group("/users")
	adminUserRoutes.Use(middleware.AdminAuthMiddleWare())
	{
		adminUserRoutes.PUT("/:username", router.controller.Handle_PromoteUser)
	}

	router.Router.Run(host)
}
