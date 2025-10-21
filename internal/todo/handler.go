package todo

import (
	"github.com/HatefBarari/todo-api/config"
	"github.com/HatefBarari/todo-api/internal/pkg/httputil"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	svc *Service
}

func NewHandler(cfg *config.Config) *Handler {
	return &Handler{svc: NewService(cfg)}
}

func (h *Handler) List(c echo.Context) error {
	userID := c.Get("userID").(string)
	list, err := h.svc.List(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(500, httputil.NewError(500, err.Error()))
	}
	return c.JSON(200, httputil.OK(list))
}
func (h *Handler) Create(c echo.Context) error {
	userID := c.Get("userID").(string)
	var req CreateRequest
	if err := httputil.BindAndValidate(c, &req); err != nil {
		return c.JSON(400, httputil.NewError(400, err.Error()))
	}
	resp, err := h.svc.Create(c.Request().Context(), userID, req)
	if err != nil {
		return c.JSON(500, httputil.NewError(500, err.Error()))
	}
	return c.JSON(201, httputil.OK(resp))
}
func (h *Handler) Get(c echo.Context) error {
	userID := c.Get("userID").(string)
	id := c.Param("id")
	resp, err := h.svc.Get(c.Request().Context(), id, userID)
	if err != nil {
		if err.Error() == "todo not found" {
			return c.JSON(404, httputil.NewError(404, err.Error()))
		}
		return c.JSON(500, httputil.NewError(500, err.Error()))
	}
	return c.JSON(200, httputil.OK(resp))
}
func (h *Handler) Update(c echo.Context) error {
	userID := c.Get("userID").(string)
	id := c.Param("id")
	var req UpdateRequest
	if err := httputil.BindAndValidate(c, &req); err != nil {
		return c.JSON(400, httputil.NewError(400, err.Error()))
	}
	resp, err := h.svc.Update(c.Request().Context(), id, userID, req)
	if err != nil {
		if err.Error() == "todo not found" {
			return c.JSON(404, httputil.NewError(404, err.Error()))
		}
		return c.JSON(500, httputil.NewError(500, err.Error()))
	}
	return c.JSON(200, httputil.OK(resp))
}
func (h *Handler) Delete(c echo.Context) error {
	userID := c.Get("userID").(string)
	id := c.Param("id")
	if err := h.svc.Delete(c.Request().Context(), id, userID); err != nil {
		if err.Error() == "todo not found" {
			return c.JSON(404, httputil.NewError(404, err.Error()))
		}
		return c.JSON(500, httputil.NewError(500, err.Error()))
	}
	return c.JSON(204, nil)
}