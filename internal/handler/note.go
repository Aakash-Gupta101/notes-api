package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Aakash-Gupta101/notes-api/internal/middleware"
	"github.com/Aakash-Gupta101/notes-api/internal/service"
	"github.com/Aakash-Gupta101/notes-api/pkg/response"
)

type noteRequest struct {
	Title    string `json:"title" binding:"required,min=2,max=200"`
	Body     string `json:"body" binding:"max=10000"`
	Pinned   bool   `json:"pinned"`
	Priority string `json:"priority" binding:"omitempty,oneof=low medium high"`
}

type listQuery struct {
	Search string `form:"search"`
	Sort   string `form:"sort" binding:"omitempty,oneof=newest oldest title"`
}

func (r noteRequest) toInput() service.NoteInput {
	return service.NoteInput{Title: r.Title, Body: r.Body, Pinned: r.Pinned, Priority: r.Priority}
}

type NoteHandler struct {
	svc *service.NoteService
}

func NewNoteHandler(svc *service.NoteService) *NoteHandler {
	useJSONFieldNames()
	return &NoteHandler{svc: svc}
}

func (h *NoteHandler) RegisterRoutes(rg *gin.RouterGroup) {
	notes := rg.Group("/notes")
	notes.POST("", h.create)
	notes.GET("", h.list)
	notes.GET("/:id", h.get)
	notes.PUT("/:id", h.update)
	notes.DELETE("/:id", h.delete)
}

func (h *NoteHandler) create(c *gin.Context) {
	var req noteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(bindError(err))
		return
	}
	note, err := h.svc.Create(c.Request.Context(), c.GetUint(middleware.UserIDKey), req.toInput())
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, note)
}

func (h *NoteHandler) list(c *gin.Context) {
	var q listQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.Error(bindError(err))
		return
	}
	notes, err := h.svc.List(c.Request.Context(), c.GetUint(middleware.UserIDKey), q.Search, q.Sort)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, notes)
}

func (h *NoteHandler) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	note, err := h.svc.Get(c.Request.Context(), c.GetUint(middleware.UserIDKey), id)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, note)
}

func (h *NoteHandler) update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req noteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(bindError(err))
		return
	}
	note, err := h.svc.Update(c.Request.Context(), c.GetUint(middleware.UserIDKey), id, req.toInput())
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, note)
}

func (h *NoteHandler) delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), c.GetUint(middleware.UserIDKey), c.GetString(middleware.RoleKey), id); err != nil {
		c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.Error(&response.AppError{Status: http.StatusBadRequest, Code: "invalid_id", Message: "invalid note id"})
		return 0, false
	}
	return uint(id), true
}
