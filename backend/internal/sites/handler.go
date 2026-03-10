package sites

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/rankpulse/backend/internal/auth"
	"go.uber.org/zap"
)

type Handler struct {
	service  *Service
	logger   *zap.Logger
	validate *validator.Validate
}

func NewHandler(service *Service, logger *zap.Logger) *Handler {
	return &Handler{
		service:  service,
		logger:   logger,
		validate: validator.New(),
	}
}

func (h *Handler) Create(c echo.Context) error {
	claims := c.Get("claims").(*auth.Claims)

	var req CreateSiteRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	// TODO: Get plan from org/subscription
	plan := "starter"

	site, err := h.service.CreateSite(c.Request().Context(), claims.OrgID, &req, plan)
	if err != nil {
		h.logger.Error("failed to create site", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create site")
	}

	h.logger.Info("site created", zap.String("site_id", site.ID.String()), zap.String("org_id", claims.OrgID.String()))
	return c.JSON(http.StatusCreated, site)
}

func (h *Handler) List(c echo.Context) error {
	claims := c.Get("claims").(*auth.Claims)

	sites, err := h.service.ListSites(c.Request().Context(), claims.OrgID)
	if err != nil {
		h.logger.Error("failed to list sites", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list sites")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"sites": sites,
	})
}

func (h *Handler) Get(c echo.Context) error {
	claims := c.Get("claims").(*auth.Claims)
	siteID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid site ID")
	}

	site, err := h.service.GetSite(c.Request().Context(), siteID, claims.OrgID)
	if err != nil {
		h.logger.Error("failed to get site", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get site")
	}

	if site == nil {
		return echo.NewHTTPError(http.StatusNotFound, "site not found")
	}

	return c.JSON(http.StatusOK, site)
}

func (h *Handler) Update(c echo.Context) error {
	claims := c.Get("claims").(*auth.Claims)
	siteID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid site ID")
	}

	var req UpdateSiteRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	site, err := h.service.UpdateSite(c.Request().Context(), siteID, claims.OrgID, &req)
	if err != nil {
		h.logger.Error("failed to update site", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update site")
	}

	return c.JSON(http.StatusOK, site)
}

func (h *Handler) Delete(c echo.Context) error {
	claims := c.Get("claims").(*auth.Claims)
	siteID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid site ID")
	}

	if err := h.service.DeleteSite(c.Request().Context(), siteID, claims.OrgID); err != nil {
		h.logger.Error("failed to delete site", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete site")
	}

	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) GetSettings(c echo.Context) error {
	claims := c.Get("claims").(*auth.Claims)
	siteID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid site ID")
	}

	settings, err := h.service.GetSettings(c.Request().Context(), siteID, claims.OrgID)
	if err != nil {
		h.logger.Error("failed to get settings", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get settings")
	}

	return c.JSON(http.StatusOK, settings)
}

func (h *Handler) UpdateSettings(c echo.Context) error {
	claims := c.Get("claims").(*auth.Claims)
	siteID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid site ID")
	}

	var req UpdateSettingsRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	settings, err := h.service.UpdateSettings(c.Request().Context(), siteID, claims.OrgID, &req)
	if err != nil {
		h.logger.Error("failed to update settings", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update settings")
	}

	return c.JSON(http.StatusOK, settings)
}
