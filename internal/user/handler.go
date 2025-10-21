package user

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

func (h *Handler) Register(c echo.Context) error {
	var req RegisterRequest
	if err := httputil.BindAndValidate(c, &req); err != nil {
		return c.JSON(400, httputil.NewError(400, err.Error()))
	}
	resp, err := h.svc.Register(c.Request().Context(), req)
	if err != nil {
		return c.JSON(400, httputil.NewError(400, err.Error()))
	}
	return c.JSON(201, httputil.OK(resp))
}

func (h *Handler) Login(c echo.Context) error {
	var req LoginRequest
	if err := httputil.BindAndValidate(c, &req); err != nil {
		return c.JSON(400, httputil.NewError(400, err.Error()))
	}
	resp, err := h.svc.Login(c.Request().Context(), req)
	if err != nil {
		return c.JSON(401, httputil.NewError(401, err.Error()))
	}
	return c.JSON(200, httputil.OK(resp))
}

func (h *Handler) Refresh(c echo.Context) error {
	var req RefreshRequest
	if err := httputil.BindAndValidate(c, &req); err != nil {
		return c.JSON(400, httputil.NewError(400, err.Error()))
	}
	resp, err := h.svc.Refresh(c.Request().Context(), req.RefreshToken)
	if err != nil {
		return c.JSON(401, httputil.NewError(401, err.Error()))
	}
	return c.JSON(200, httputil.OK(resp))
}