package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/juanosma5-dotcom/go-tasks-api/config"
	"github.com/juanosma5-dotcom/go-tasks-api/models"
)

// Crear tarea
func CreateTask(c *gin.Context) {
	var task models.Task
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	config.DB.Create(&task)
	c.JSON(http.StatusCreated, task)
}

// Listar tareas
func GetTasks(c *gin.Context) {
	var tasks []models.Task
	config.DB.Find(&tasks)
	c.JSON(http.StatusOK, tasks)
}

// Obtener tarea específica
func GetTask(c *gin.Context) {
	id := c.Param("id")
	var task models.Task
	if err := config.DB.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}
	c.JSON(http.StatusOK, task)
}

// Actualizar tarea
func UpdateTask(c *gin.Context) {
	id := c.Param("id")
	var task models.Task
	if err := config.DB.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	config.DB.Save(&task)
	c.JSON(http.StatusOK, task)
}

// Eliminar tarea
func DeleteTask(c *gin.Context) {
	id := c.Param("id")
	config.DB.Delete(&models.Task{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "Task deleted"})
}
