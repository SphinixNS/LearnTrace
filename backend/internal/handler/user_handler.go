package handler

import (
	"backend/internal/repository"
	"backend/internal/response"
	"backend/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) GetUsers(c *gin.Context) {
	search := c.Query("search")
	role := c.Query("role")
	statusStr := c.Query("status")
	pageStr := c.Query("page")
	limitStr := c.Query("limit")

	var status *bool
	if statusStr == "active" {
		t := true
		status = &t
	} else if statusStr == "inactive" {
		f := false
		status = &f
	}

	page, _ := strconv.Atoi(pageStr)
	if page <= 0 {
		page = 1
	}
	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 {
		limit = 10
	}

	filters := repository.UserFilters{
		Search: search,
		Role:   role,
		Status: status,
		Limit:  limit,
		Offset: (page - 1) * limit,
	}

	data, err := h.userService.GetUsers(filters)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil daftar pengguna", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Daftar pengguna berhasil diambil", data)
}

func (h *UserHandler) ToggleStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID tidak valid", nil)
		return
	}

	if err := h.userService.ToggleUserStatus(id); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengubah status pengguna", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Status pengguna berhasil diubah", nil)
}
