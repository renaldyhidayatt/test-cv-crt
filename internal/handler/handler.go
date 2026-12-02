package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v5"

	"hello/internal/domain"
	httpx "hello/internal/middlewares"
	"hello/internal/service"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Register(g *echo.Group) {
	g.GET("/products", h.List)
	g.GET("/products/:id", h.Get)
	g.POST("/products", h.Create)
	g.PUT("/products/:id", h.Update)
	g.DELETE("/products/:id", h.Delete)
}

func (h *Handler) List(c *echo.Context) error {
	params, err := parseListParams(c)
	if err != nil {
		return err
	}

	page, err := h.svc.List(c.Request().Context(), params)
	if err != nil {
		return err
	}

	return httpx.JSON(c, http.StatusOK, "Products retrieved successfully", page.Items, map[string]any{
		"page":        page.Page,
		"limit":       page.Limit,
		"total":       page.Total,
		"total_pages": page.TotalPages,
	})
}

func (h *Handler) Get(c *echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil {
		return err
	}

	p, err := h.svc.Get(c.Request().Context(), id)
	if err != nil {
		return err
	}

	return httpx.JSON(c, http.StatusOK, "Product retrieved successfully", p, nil)
}

func (h *Handler) Create(c *echo.Context) error {
	if err := requireJSON(c); err != nil {
		return err
	}

	var in domain.Input
	if err := c.Bind(&in); err != nil {
		return domain.BadRequest("invalid request body: " + bindMessage(err))
	}

	p, err := h.svc.Create(c.Request().Context(), in)
	if err != nil {
		return err
	}

	return httpx.JSON(c, http.StatusCreated, "Product created successfully", p, nil)
}

func (h *Handler) Update(c *echo.Context) error {
	if err := requireJSON(c); err != nil {
		return err
	}

	id, err := parseID(c.Param("id"))
	if err != nil {
		return err
	}

	var in domain.Input
	if err := c.Bind(&in); err != nil {
		return domain.BadRequest("invalid request body: " + bindMessage(err))
	}

	p, err := h.svc.Update(c.Request().Context(), id, in)
	if err != nil {
		return err
	}

	return httpx.JSON(c, http.StatusOK, "Product updated successfully", p, nil)
}

func (h *Handler) Delete(c *echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil {
		return err
	}

	if err := h.svc.Delete(c.Request().Context(), id); err != nil {
		return err
	}

	return httpx.JSON(c, http.StatusOK, "Product deleted successfully", nil, nil)
}

func parseID(raw string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id <= 0 {
		return 0, domain.BadRequest("product id must be a positive integer")
	}
	return id, nil
}

func parseListParams(c *echo.Context) (domain.ListParams, error) {
	page, err := intQuery(c, "page")
	if err != nil {
		return domain.ListParams{}, err
	}
	limit, err := intQuery(c, "limit")
	if err != nil {
		return domain.ListParams{}, err
	}

	return domain.ListParams{
		Search: c.QueryParam("search"),
		Page:   page,
		Limit:  limit,
		Sort:   c.QueryParam("sort"),
		Order:  c.QueryParam("order"),
	}, nil
}

func intQuery(c *echo.Context, name string) (int, error) {
	raw := c.QueryParam(name)
	if raw == "" {
		return 0, nil
	}

	value, err := strconv.Atoi(raw)
	if err != nil || value < 0 {
		return 0, domain.Validation(map[string]string{
			name: "must be a positive integer",
		})
	}
	return value, nil
}

func requireJSON(c *echo.Context) error {
	contentType := c.Request().Header.Get(echo.HeaderContentType)
	if contentType == "" || strings.HasPrefix(strings.ToLower(contentType), "application/json") {
		return nil
	}
	return domain.New(http.StatusUnsupportedMediaType, "content type must be application/json")
}

func bindMessage(err error) string {
	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) {
		if httpErr.Code == http.StatusUnsupportedMediaType {
			return "content type must be application/json"
		}
		if httpErr.Message != "" && httpErr.Message != http.StatusText(httpErr.Code) {
			return httpErr.Message
		}
	}
	return "body must be valid JSON"
}
