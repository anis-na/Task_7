package controllers

import (
	"TASK/data"
	"TASK/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	Task_serv *data.Task_service
	User_serv *data.User_service
}

func New_controller() *Controller {
	task_serv, err1 := data.New_task_service()
	user_serv, err2 := data.New_user_service()
	if err1 != nil || err2 != nil {
		return nil
	}
	return &Controller{Task_serv: task_serv, User_serv: user_serv}

}

func (contr *Controller) Handle_PromoteUser(ctx *gin.Context) {
	username := ctx.Param("username")
	err := contr.User_serv.Promote(username)

	if err != nil {
		ctx.IndentedJSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	ctx.IndentedJSON(http.StatusOK, gin.H{
		"message": "user promoted to admin successfully",
	})
}
func (contr *Controller) Handle_Login(ctx *gin.Context) {
	var request data.UserCredentials
	err := ctx.BindJSON(&request)
	if err != nil {
		ctx.IndentedJSON(http.StatusBadRequest, gin.H{
			"error": "user structure not compatible",
		})
		return
	}
	tokenstr, err := contr.User_serv.Login(request)
	if err != nil {
		ctx.IndentedJSON(401, gin.H{
			"error": err.Error(),
		})
		return
	}
	ctx.IndentedJSON(http.StatusOK, gin.H{
		"message": "loged in successfully",
		"token":   tokenstr,
	})

}
func (contr *Controller) Handle_Register(ctx *gin.Context) {
	var request data.UserCredentials
	err := ctx.BindJSON(&request)
	if err != nil {
		ctx.IndentedJSON(http.StatusBadRequest, gin.H{
			"error": "user structure not compatible",
		})
		return
	}
	err = contr.User_serv.Register(request)
	if err != nil {
		ctx.IndentedJSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	ctx.IndentedJSON(http.StatusCreated, gin.H{
		"message": "user registered successfully",
	})
}

func (contr *Controller) Handle_GetAllTasks(ctx *gin.Context) {
	ans, err := contr.Task_serv.GetAllTasks()
	if err == nil {
		ctx.IndentedJSON(http.StatusOK, ans)
	} else {
		ctx.IndentedJSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
	}
}

func (contr *Controller) Handle_GetTask(ctx *gin.Context) {
	id := ctx.Param("id")
	task, err := contr.Task_serv.GetTask(id)
	if err != nil {
		if err.Error() == "the task you are looking for does not exist" {
			ctx.IndentedJSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			ctx.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}

	} else {
		ctx.IndentedJSON(http.StatusOK, task)
	}

}
func (contr *Controller) Handle_DeleteTask(ctx *gin.Context) {
	id := ctx.Param("id")
	err := contr.Task_serv.DeleteTask(id)
	if err != nil {
		if err.Error() == "the task you are looking for does not exist" {
			ctx.IndentedJSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			ctx.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}

	} else {
		ctx.IndentedJSON(http.StatusOK, nil)
	}

}

func (contr *Controller) Handle_AddTask(ctx *gin.Context) {
	var task models.Task
	err := ctx.BindJSON(&task)

	if err != nil {
		ctx.IndentedJSON(http.StatusBadRequest, gin.H{
			"error": "task structure not compatible",
		})
	} else {
		err := contr.Task_serv.AddTask(task)
		if err == nil {
			ctx.IndentedJSON(http.StatusCreated, nil)
		} else {
			ctx.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}

	}

}

func (contr *Controller) Handle_UPdateTask(ctx *gin.Context) {
	var task models.Task
	err := ctx.BindJSON(&task)

	if err != nil {
		ctx.IndentedJSON(http.StatusBadRequest, gin.H{
			"error": "task structure not compatible",
		})
	} else {
		err := contr.Task_serv.UpdateTask(task)
		if err == nil {
			ctx.IndentedJSON(http.StatusOK, nil)
		} else {
			if err.Error() == "the task you are looking for does not exist" {
				ctx.IndentedJSON(http.StatusNotFound, gin.H{"error": err.Error()})
			} else {
				ctx.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
		}
	}

}
