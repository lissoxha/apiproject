package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/lissoxha/apiproject/internal/model"
	"github.com/lissoxha/apiproject/internal/service"
)

type TaskHandler struct{ tasks service.TaskService }

func NewTaskHandler(tasks service.TaskService) *TaskHandler { return &TaskHandler{tasks: tasks} }

type taskCreateReq struct {
	Title       string           `json:"title" binding:"required"`
	Description string           `json:"description"`
	Status      model.TaskStatus `json:"status"`
}

func userIDFrom(c *gin.Context) uint {
	v, _ := c.Get("userID")
	if id, ok := v.(uint); ok {
		return id
	}
	return 0
}

func (h *TaskHandler) Create(c *gin.Context) {
	var req taskCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Status == "" {
		req.Status = model.StatusNew
	}
	t, err := h.tasks.Create(c, userIDFrom(c), req.Title, req.Description, req.Status)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, t)
}

func (h *TaskHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	t, err := h.tasks.Get(c, userIDFrom(c), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, t)
}

func (h *TaskHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req taskCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Status == "" {
		req.Status = model.StatusNew
	}
	t, err := h.tasks.Update(c, userIDFrom(c), uint(id), req.Title, req.Description, req.Status)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, t)
}

func (h *TaskHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.tasks.Delete(c, userIDFrom(c), uint(id)); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *TaskHandler) List(c *gin.Context) {
	var statusPtr *model.TaskStatus
	if s := c.Query("status"); s != "" {
		ss := model.TaskStatus(s)
		statusPtr = &ss
	}
	var qPtr *string
	if q := c.Query("q"); q != "" {
		qPtr = &q
	}
	tasks, err := h.tasks.List(c, userIDFrom(c), statusPtr, qPtr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, tasks)
}
