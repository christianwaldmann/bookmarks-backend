package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"bookmarks-backend/models"

	"github.com/gin-gonic/gin"
)

type BookmarkHandler struct {
	DB *sql.DB
}

func NewBookmarkHandler(db *sql.DB) *BookmarkHandler {
	return &BookmarkHandler{DB: db}
}

type BookmarkRequest struct {
	Text     string `json:"text" binding:"required,max=500"`
	URL      string `json:"url" binding:"required,max=3000"`
	Category string `json:"category" binding:"required,max=255"`
}

func (h *BookmarkHandler) List(c *gin.Context) {
	userID := c.GetInt("user_id")

	bookmarks, err := models.GetBookmarksByUser(h.DB, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch bookmarks"})
		return
	}

	c.JSON(http.StatusOK, bookmarks)
}

func (h *BookmarkHandler) Create(c *gin.Context) {
	var req BookmarkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetInt("user_id")

	bookmark, err := models.CreateBookmark(h.DB, req.Text, req.URL, req.Category, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create bookmark"})
		return
	}

	c.JSON(http.StatusCreated, bookmark)
}

func (h *BookmarkHandler) Get(c *gin.Context) {
	userID := c.GetInt("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	bookmark, err := models.GetBookmarkByID(h.DB, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "bookmark not found"})
		return
	}

	if bookmark.OwnerID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "not your bookmark"})
		return
	}

	c.JSON(http.StatusOK, bookmark)
}

func (h *BookmarkHandler) Update(c *gin.Context) {
	userID := c.GetInt("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	bookmark, err := models.GetBookmarkByID(h.DB, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "bookmark not found"})
		return
	}

	if bookmark.OwnerID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "not your bookmark"})
		return
	}

	var req BookmarkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := models.UpdateBookmark(h.DB, id, req.Text, req.URL, req.Category); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update bookmark"})
		return
	}

	updated, _ := models.GetBookmarkByID(h.DB, id)
	c.JSON(http.StatusOK, updated)
}

func (h *BookmarkHandler) Delete(c *gin.Context) {
	userID := c.GetInt("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	bookmark, err := models.GetBookmarkByID(h.DB, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "bookmark not found"})
		return
	}

	if bookmark.OwnerID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "not your bookmark"})
		return
	}

	if err := models.DeleteBookmark(h.DB, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete bookmark"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "bookmark deleted"})
}