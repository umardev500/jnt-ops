package scanner

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/umardev500/jnt-ops/internal/ent"
	"github.com/umardev500/jnt-ops/internal/module"
	"github.com/umardev500/jnt-ops/internal/module/auth"
	"github.com/umardev500/jnt-ops/internal/platform/pagination"
	"github.com/umardev500/jnt-ops/internal/platform/upload"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router fiber.Router, guard module.Guard) {
	router.Get("/maintenance", guard("scanners", "read"), h.ListMaintenanceQueue)
	scanners := router.Group("/scanners")
	scanners.Get("", guard("scanners", "read"), h.List)
	scanners.Post("", guard("scanners", "create"), h.Create)
	scanners.Get("/by-android-id/:androidId", guard("scanners", "read"), h.GetByAndroidID)
	scanners.Get("/history", guard("scanners", "read"), h.History)
	scanners.Get("/:id/maintenance", guard("scanners", "read"), h.ListScannerMaintenance)
	scanners.Post("/:id/maintenance", guard("scanners", "maintenance"), h.ReportMaintenance)
	scanners.Get("/:id/maintenance/:maintenanceId/steps", guard("scanners", "read"), h.ListMaintenanceSteps)
	scanners.Patch("/:id/maintenance/:maintenanceId", guard("scanners", "maintenance"), h.UpdateMaintenance)
	scanners.Post("/:id/checkout", guard("scanners", "checkout"), h.Checkout)
	scanners.Post("/:id/return", guard("scanners", "return"), h.Return)
	scanners.Get("/:id", guard("scanners", "read"), h.Get)
	scanners.Put("/:id", guard("scanners", "update"), h.Update)
	scanners.Patch("/:id", guard("scanners", "update"), h.Patch)
	scanners.Patch("/:id/status", guard("scanners", "update"), h.SetStatus)
	scanners.Patch("/:id/restore", guard("scanners", "update"), h.Restore)
	scanners.Delete("/:id/hard", guard("scanners", "hard_delete"), h.HardDelete)
	scanners.Delete("/:id", guard("scanners", "delete"), h.Delete)
}

func (h *Handler) GetByAndroidID(c fiber.Ctx) error {
	item, err := h.service.GetByAndroidID(c.Context(), c.Params("androidId"))
	if err != nil {
		if ent.IsNotFound(err) {
			return fiber.NewError(fiber.StatusNotFound, "scanner not found")
		}
		return scannerError(err, "failed to get scanner by Android ID")
	}
	return c.JSON(item)
}

func (h *Handler) ListMaintenanceQueue(c fiber.Ctx) error {
	return h.listMaintenance(c, 0)
}

func (h *Handler) ListScannerMaintenance(c fiber.Ctx) error {
	scannerID, err := parseScannerID(c.Params("id"))
	if err != nil {
		return err
	}
	return h.listMaintenance(c, scannerID)
}

func (h *Handler) listMaintenance(c fiber.Ctx, scannerID int) error {
	page, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	page.Search, err = pagination.ParseSearch(c.Query("q"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	filters := MaintenanceFilters{Status: MaintenanceStatus(c.Query("status"))}
	if value := c.Query("active"); value != "" {
		active, parseErr := strconv.ParseBool(value)
		if parseErr != nil {
			return fiber.NewError(fiber.StatusBadRequest, "active must be true or false")
		}
		filters.Active = &active
	}
	items, err := h.service.ListMaintenance(c.Context(), page, scannerID, filters)
	if err != nil {
		return scannerError(err, "failed to list scanner maintenance")
	}
	return c.JSON(items)
}

func (h *Handler) ReportMaintenance(c fiber.Ctx) error {
	scannerID, err := parseScannerID(c.Params("id"))
	if err != nil {
		return err
	}
	claims, ok := auth.ClaimsFromContext(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "authentication is required")
	}
	var input MaintenanceReportInput
	if err := decodeScannerBody(c, &input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	item, err := h.service.ReportMaintenance(c.Context(), scannerID, claims.UserID, input)
	if err != nil {
		return scannerError(err, "failed to report scanner maintenance")
	}
	return c.Status(fiber.StatusCreated).JSON(item)
}

func (h *Handler) UpdateMaintenance(c fiber.Ctx) error {
	scannerID, err := parseScannerID(c.Params("id"))
	if err != nil {
		return err
	}
	recordID, err := parseScannerID(c.Params("maintenanceId"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "maintenance id must be a positive integer")
	}
	var input MaintenanceUpdateInput
	if err := decodeScannerBody(c, &input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	claims, ok := auth.ClaimsFromContext(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "authentication is required")
	}
	item, err := h.service.UpdateMaintenance(c.Context(), scannerID, recordID, claims.UserID, input)
	if err != nil {
		return scannerError(err, "failed to update scanner maintenance")
	}
	return c.JSON(item)
}

func (h *Handler) ListMaintenanceSteps(c fiber.Ctx) error {
	scannerID, err := parseScannerID(c.Params("id"))
	if err != nil {
		return err
	}
	id, err := parseScannerID(c.Params("maintenanceId"))
	if err != nil {
		return err
	}
	page, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	items, err := h.service.ListMaintenanceSteps(c.Context(), scannerID, id, page)
	if err != nil {
		return scannerError(err, "failed to list maintenance steps")
	}
	return c.JSON(items)
}

func (h *Handler) List(c fiber.Ctx) error {
	page, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	page.Search, err = pagination.ParseSearch(c.Query("q"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	filters := ListFilters{Status: c.Query("status")}
	if value := c.Query("deleted"); value != "" {
		deleted, parseErr := strconv.ParseBool(value)
		if parseErr != nil {
			return fiber.NewError(fiber.StatusBadRequest, "deleted must be true or false")
		}
		filters.Deleted = &deleted
	}
	items, err := h.service.List(c.Context(), page, filters)
	if err != nil {
		return scannerError(err, "failed to list scanners")
	}
	return c.JSON(items)
}

func (h *Handler) Get(c fiber.Ctx) error {
	id, err := parseScannerID(c.Params("id"))
	if err != nil {
		return err
	}
	item, err := h.service.Get(c.Context(), id)
	if err != nil {
		return scannerError(err, "failed to get scanner")
	}
	return c.JSON(item)
}

func (h *Handler) Create(c fiber.Ctx) error {
	var input ScannerInput
	if err := decodeScannerBody(c, &input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	item, err := h.service.Create(c.Context(), input)
	if err != nil {
		return scannerError(err, "failed to create scanner")
	}
	return c.Status(fiber.StatusCreated).JSON(item)
}

func (h *Handler) Update(c fiber.Ctx) error {
	id, err := parseScannerID(c.Params("id"))
	if err != nil {
		return err
	}
	var input ScannerInput
	if err := decodeScannerBody(c, &input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	item, err := h.service.Update(c.Context(), id, input)
	if err != nil {
		return scannerError(err, "failed to update scanner")
	}
	return c.JSON(item)
}

func (h *Handler) Patch(c fiber.Ctx) error {
	// dummy sleep
	// time.Sleep(5 * time.Second)

	id, err := parseScannerID(c.Params("id"))
	if err != nil {
		return err
	}
	var input ScannerPatchInput
	if err := decodeScannerBody(c, &input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	item, err := h.service.Patch(c.Context(), id, input)
	if err != nil {
		return scannerError(err, "failed to update scanner")
	}
	return c.JSON(item)
}

func (h *Handler) SetStatus(c fiber.Ctx) error {
	id, err := parseScannerID(c.Params("id"))
	if err != nil {
		return err
	}
	var input StatusInput
	if err := decodeScannerBody(c, &input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	item, err := h.service.SetStatus(c.Context(), id, input.Status)
	if err != nil {
		return scannerError(err, "failed to set scanner status")
	}
	return c.JSON(item)
}

func (h *Handler) Delete(c fiber.Ctx) error {
	// dummy sleep
	time.Sleep(2 * time.Second)

	id, err := parseScannerID(c.Params("id"))
	if err != nil {
		return err
	}
	claims, ok := auth.ClaimsFromContext(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "authentication is required")
	}
	if err := h.service.SoftDelete(c.Context(), id, claims.UserID); err != nil {
		return scannerError(err, "failed to delete scanner")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) HardDelete(c fiber.Ctx) error {
	id, err := parseScannerID(c.Params("id"))
	if err != nil {
		return err
	}
	if err := h.service.HardDelete(c.Context(), id); err != nil {
		return scannerError(err, "failed to permanently delete scanner")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) Restore(c fiber.Ctx) error {
	// dummy sleep
	time.Sleep(2 * time.Second)

	id, err := parseScannerID(c.Params("id"))
	if err != nil {
		return err
	}
	item, err := h.service.Restore(c.Context(), id)
	if err != nil {
		return scannerError(err, "failed to restore scanner")
	}
	return c.JSON(item)
}

func (h *Handler) History(c fiber.Ctx) error {
	return h.listHistory(c, 0)
}

func (h *Handler) listHistory(c fiber.Ctx, scannerID int) error {
	page, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	page.Search, err = pagination.ParseSearch(c.Query("q"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	filters := HistoryFilters{}
	if value := c.Query("user_id"); value != "" {
		filters.UserID, err = parseScannerID(value)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "user_id must be a positive integer")
		}
	}
	if value := c.Query("active"); value != "" {
		active, parseErr := strconv.ParseBool(value)
		if parseErr != nil {
			return fiber.NewError(fiber.StatusBadRequest, "active must be true or false")
		}
		filters.Active = &active
	}
	if value := c.Query("scanner_id"); value != "" {
		if scannerID != 0 {
			return fiber.NewError(fiber.StatusBadRequest, "scanner_id cannot be combined with scanner-specific history")
		}
		scannerID, err = parseScannerID(value)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "scanner_id must be a positive integer")
		}
	}
	items, err := h.service.History(c.Context(), scannerID, page, filters)
	if err != nil {
		return scannerError(err, "failed to get scanner history")
	}
	return c.JSON(items)
}

func (h *Handler) Checkout(c fiber.Ctx) error {
	return h.checkoutOrReturn(c, true)
}

func (h *Handler) Return(c fiber.Ctx) error {
	return h.checkoutOrReturn(c, false)
}

func (h *Handler) checkoutOrReturn(c fiber.Ctx, checkout bool) error {
	id, err := parseScannerID(c.Params("id"))
	if err != nil {
		return err
	}
	claims, ok := auth.ClaimsFromContext(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "authentication is required")
	}
	photo, closePhoto, err := openScannerPhoto(c)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "photo upload is invalid")
	}
	defer closePhoto()
	if checkout {
		transaction, err := h.service.Checkout(c.Context(), id, claims.UserID, photo)
		if err != nil {
			return scannerError(err, "failed to check out scanner")
		}
		return c.Status(fiber.StatusCreated).JSON(transaction)
	}
	transaction, err := h.service.Return(c.Context(), id, claims.UserID, photo)
	if err != nil {
		return scannerError(err, "failed to return scanner")
	}
	return c.JSON(transaction)
}

func openScannerPhoto(c fiber.Ctx) (io.Reader, func(), error) {
	fileHeader, err := c.FormFile("photo")
	if err != nil {
		return nil, func() {}, nil
	}
	file, err := fileHeader.Open()
	if err != nil {
		return nil, func() {}, err
	}
	return file, func() { _ = file.Close() }, nil
}

func parseScannerID(value string) (int, error) {
	id, err := strconv.Atoi(value)
	if err != nil || id <= 0 {
		return 0, fiber.NewError(fiber.StatusBadRequest, "scanner id must be a positive integer")
	}
	return id, nil
}

func decodeScannerBody(c fiber.Ctx, destination any) error {
	decoder := json.NewDecoder(bytes.NewReader(c.Body()))
	decoder.DisallowUnknownFields()
	return decoder.Decode(destination)
}

func scannerError(err error, message string) error {
	switch {
	case errors.Is(err, ErrInvalidInput):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case errors.Is(err, ErrPhotoRequired):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case errors.Is(err, upload.ErrInvalidFile):
		return fiber.NewError(fiber.StatusBadRequest, "photo must be a JPEG, PNG, or WebP image up to 5 MB")
	case errors.Is(err, ErrCheckoutOwnerMismatch):
		return fiber.NewError(fiber.StatusForbidden, "scanner is checked out by another user")
	case errors.Is(err, ErrUnavailable), errors.Is(err, ErrNotCheckedOut), errors.Is(err, ErrHasHistory), errors.Is(err, ErrActiveMaintenance), errors.Is(err, ErrMaintenanceTransition):
		return fiber.NewError(fiber.StatusConflict, err.Error())
	case ent.IsNotFound(err):
		return fiber.NewError(fiber.StatusNotFound, "scanner or maintenance record not found")
	case ent.IsConstraintError(err):
		return fiber.NewError(fiber.StatusConflict, "asset tag or serial number already exists")
	default:
		return fiber.NewError(fiber.StatusInternalServerError, message)
	}
}
