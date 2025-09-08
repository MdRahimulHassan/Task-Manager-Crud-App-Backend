package main

import (
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Task model
type Task struct {
	ID          int    `json:"id"`
	Title       string `json:"title" binding:"required"`
	Description string `json:"description,omitempty"`
	Status      string `json:"status"`
}

// In-memory storage
var tasks []Task
var idCounter = 1

func main() {
	router := gin.Default()

	// CRUD routes
	router.POST("/tasks", createTask)
	router.GET("/tasks", getTasks)
	router.GET("/tasks/:id", getTaskByID)
	router.PUT("/tasks/:id", updateTask)
	router.DELETE("/tasks/:id", deleteTask)

	// Start server
	router.Run(":3000")
}

// Create a new task
func createTask(c *gin.Context) {
	var newTask Task
	if err := c.ShouldBindJSON(&newTask); err != nil || newTask.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title is required"})
		return
	}

	newTask.ID = idCounter
	idCounter++
	if newTask.Status == "" {
		newTask.Status = "To Do"
	}

	tasks = append(tasks, newTask)
	c.JSON(http.StatusCreated, newTask)
}

// Get all tasks with optional filters, sorting, and search
func getTasks(c *gin.Context) {
	filterStatus := c.Query("status")
	sortBy := c.Query("sortBy")
	search := c.Query("search")

	// Copy tasks into a new slice
	result := make([]Task, len(tasks))
	copy(result, tasks)

	// Filtering
	if filterStatus != "" {
		filtered := []Task{}
		for _, t := range result {
			if strings.EqualFold(t.Status, filterStatus) {
				filtered = append(filtered, t)
			}
		}
		result = filtered
	}

	// Search
	if search != "" {
		filtered := []Task{}
		for _, t := range result {
			if strings.Contains(strings.ToLower(t.Title), strings.ToLower(search)) ||
				strings.Contains(strings.ToLower(t.Description), strings.ToLower(search)) {
				filtered = append(filtered, t)
			}
		}
		result = filtered
	}

	// Sorting
	if sortBy != "" {
		switch sortBy {
		case "title":
			sort.Slice(result, func(i, j int) bool {
				return strings.ToLower(result[i].Title) < strings.ToLower(result[j].Title)
			})
		case "status":
			sort.Slice(result, func(i, j int) bool {
				return strings.ToLower(result[i].Status) < strings.ToLower(result[j].Status)
			})
		}
	}

	c.JSON(http.StatusOK, result)
}

// Get task by ID
func getTaskByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	for _, t := range tasks {
		if t.ID == id {
			c.JSON(http.StatusOK, t)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
}

// Update task
func updateTask(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	for i, t := range tasks {
		if t.ID == id {
			var updatedTask Task
			if err := c.ShouldBindJSON(&updatedTask); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
				return
			}

			// Update fields
			if updatedTask.Title != "" {
				tasks[i].Title = updatedTask.Title
			}
			if updatedTask.Description != "" {
				tasks[i].Description = updatedTask.Description
			}
			if updatedTask.Status != "" {
				tasks[i].Status = updatedTask.Status
			}

			c.JSON(http.StatusOK, tasks[i])
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
}

// Delete task
func deleteTask(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	for i, t := range tasks {
		if t.ID == id {
			deleted := t
			tasks = append(tasks[:i], tasks[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "Task deleted", "task": deleted})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
}
