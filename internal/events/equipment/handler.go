package equipment

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	authsession "myapp/internal/auth_session"
	"myapp/internal/events/common"
	"myapp/internal/users"
	"myapp/pkg/logger"

	"github.com/julienschmidt/httprouter"
)

const authCookieName = "auth_session"

type Handler struct {
	service        *Service
	userService    users.Service
	sessionService *authsession.Service
	log            *logger.Logger
}

type createEquipmentRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type updateEquipmentRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type createVenueEquipmentRequest struct {
	EquipmentID int64   `json:"equipment_id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Notes       string  `json:"notes"`
}

type updateVenueEquipmentRequest struct {
	EquipmentID int64    `json:"equipment_id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	IsAvailable *bool    `json:"is_available"`
	Notes       string   `json:"notes"`
	Price       *float64 `json:"price"`
}

type changeVenueEquipmentPriceRequest struct {
	Price         float64 `json:"price"`
	EffectiveFrom string  `json:"effective_from"`
	Comment       string  `json:"comment"`
}

type venueEquipmentView struct {
	ID          int64   `json:"id"`
	VenueID     int64   `json:"venue_id"`
	EquipmentID int64   `json:"equipment_id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	IsAvailable bool    `json:"is_available"`
	Notes       string  `json:"notes"`
}

func NewHandler(service *Service, userService users.Service, sessionService *authsession.Service, log *logger.Logger) *Handler {
	return &Handler{
		service:        service,
		userService:    userService,
		sessionService: sessionService,
		log: log.
			GetLoggerWithField("layer", "handler").
			GetLoggerWithField("domain", "events").
			GetLoggerWithField("module", "equipment"),
	}
}

func (h *Handler) Register(router *httprouter.Router) {
	router.GET("/equipment", h.ListEquipment)
	router.GET("/equipment/:id", h.GetEquipmentByID)
	router.POST("/equipment", h.CreateEquipment)
	router.PUT("/equipment/:id", h.UpdateEquipment)
	router.DELETE("/equipment/:id", h.DeleteEquipment)

	router.GET("/venues/items/:id/equipment", h.ListVenueEquipment)
	router.POST("/venues/items/:id/equipment", h.CreateVenueEquipment)
	router.PUT("/venue-equipment/:id", h.UpdateVenueEquipment)
	router.DELETE("/venue-equipment/:id", h.DeleteVenueEquipment)

	router.GET("/venue-equipment/:id/prices", h.ListVenueEquipmentPriceHistory)
	router.POST("/venue-equipment/:id/prices", h.ChangeVenueEquipmentPrice)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (h *Handler) currentUser(r *http.Request) (*users.User, error) {
	cookie, err := r.Cookie(authCookieName)
	if err != nil {
		return nil, err
	}

	token := strings.TrimSpace(cookie.Value)
	if token == "" {
		return nil, http.ErrNoCookie
	}

	session, err := h.sessionService.GetActive(r.Context(), token)
	if err != nil {
		return nil, err
	}

	return h.userService.GetByID(r.Context(), session.UserID)
}

func (h *Handler) requireAdmin(w http.ResponseWriter, r *http.Request) (*users.User, bool) {
	currentUser, err := h.currentUser(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
		return nil, false
	}

	if strings.ToLower(strings.TrimSpace(string(currentUser.Role))) != "admin" {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "forbidden"})
		return nil, false
	}

	return currentUser, true
}

func (h *Handler) ListEquipment(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	limit := 100
	offset := 0

	if raw := r.URL.Query().Get("limit"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			limit = v
		}
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			offset = v
		}
	}

	items, err := h.service.ListEquipment(r.Context(), limit, offset)
	if err != nil {
		h.log.WithError(err).Error("list equipment failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) GetEquipmentByID(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid equipment id"})
		return
	}

	item, err := h.service.GetEquipmentByID(r.Context(), id)
	if err != nil {
		h.log.WithError(err).Error("get equipment failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) CreateEquipment(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if _, ok := h.requireAdmin(w, r); !ok {
		return
	}

	var req createEquipmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json body"})
		return
	}

	description := strings.TrimSpace(req.Description)
	var descriptionPtr *string
	if description != "" {
		descriptionPtr = &description
	}

	item := &Equipment{
		Name:        strings.TrimSpace(req.Name),
		Description: descriptionPtr,
	}

	if err := h.service.CreateEquipment(r.Context(), item); err != nil {
		h.log.WithError(err).Error("create equipment failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) UpdateEquipment(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if _, ok := h.requireAdmin(w, r); !ok {
		return
	}

	id, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid equipment id"})
		return
	}

	var req updateEquipmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json body"})
		return
	}

	description := strings.TrimSpace(req.Description)
	var descriptionPtr *string
	if description != "" {
		descriptionPtr = &description
	}

	item := &Equipment{
		ID:          id,
		Name:        strings.TrimSpace(req.Name),
		Description: descriptionPtr,
	}

	if err := h.service.UpdateEquipment(r.Context(), item); err != nil {
		h.log.WithError(err).Error("update equipment failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"message": "equipment updated", "id": id})
}

func (h *Handler) DeleteEquipment(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if _, ok := h.requireAdmin(w, r); !ok {
		return
	}

	id, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid equipment id"})
		return
	}

	if err := h.service.DeleteEquipment(r.Context(), id); err != nil {
		h.log.WithError(err).Error("delete equipment failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"message": fmt.Sprintf("equipment %d deleted", id)})
}

func (h *Handler) ListVenueEquipment(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	venueID, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || venueID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid venue id"})
		return
	}

	links, err := h.service.ListVenueEquipment(r.Context(), venueID)
	if err != nil {
		h.log.WithError(err).Error("list venue equipment failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	catalog, err := h.service.ListEquipment(r.Context(), 500, 0)
	if err != nil {
		h.log.WithError(err).Error("list equipment catalog failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	catalogByID := make(map[int64]*Equipment, len(catalog))
	for _, item := range catalog {
		if item != nil {
			catalogByID[item.ID] = item
		}
	}

	out := make([]venueEquipmentView, 0, len(links))
	for _, link := range links {
		if link == nil {
			continue
		}

		view := venueEquipmentView{
			ID:          link.ID,
			VenueID:     link.VenueID,
			EquipmentID: link.EquipmentID,
			IsAvailable: link.IsAvailable,
		}

		if link.Notes != nil {
			view.Notes = *link.Notes
		}

		if catalogItem := catalogByID[link.EquipmentID]; catalogItem != nil {
			view.Name = catalogItem.Name
			if catalogItem.Description != nil {
				view.Description = *catalogItem.Description
			}
		}

		price, err := h.service.GetCurrentVenueEquipmentPrice(r.Context(), link.ID)
		if err == nil && price != nil {
			view.Price = price.Price
		} else if err != nil && !errors.Is(err, common.ErrNotFound) {
			h.log.WithError(err).Warn("get venue equipment price failed")
		}

		out = append(out, view)
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) CreateVenueEquipment(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	currentUser, ok := h.requireAdmin(w, r)
	if !ok {
		return
	}

	venueID, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || venueID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid venue id"})
		return
	}

	var req createVenueEquipmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json body"})
		return
	}

	equipmentID, err := h.resolveEquipmentID(r, req.EquipmentID, req.Name, req.Description)
	if err != nil {
		h.log.WithError(err).Error("resolve equipment failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	notes := strings.TrimSpace(req.Notes)
	var notesPtr *string
	if notes != "" {
		notesPtr = &notes
	}

	link := &VenueEquipment{
		VenueID:     venueID,
		EquipmentID: equipmentID,
		IsAvailable: true,
		Notes:       notesPtr,
	}

	if err := h.service.CreateVenueEquipment(r.Context(), link); err != nil {
		h.log.WithError(err).Error("create venue equipment failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	changedBy := currentUser.ID
	price := &VenueEquipmentPriceHistory{
		VenueEquipmentID: link.ID,
		Price:            req.Price,
		EffectiveFrom:    time.Now(),
		ChangedBy:        &changedBy,
	}

	if err := h.service.CreateVenueEquipmentPrice(r.Context(), price); err != nil {
		h.log.WithError(err).Error("create venue equipment price failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"item": link, "price": price})
}

func (h *Handler) resolveEquipmentID(r *http.Request, equipmentID int64, name string, description string) (int64, error) {
	if equipmentID > 0 {
		return equipmentID, nil
	}

	name = strings.TrimSpace(name)
	if name == "" {
		return 0, common.ErrNameRequired
	}

	items, err := h.service.ListEquipment(r.Context(), 500, 0)
	if err != nil {
		return 0, err
	}

	for _, item := range items {
		if item == nil {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(item.Name), name) {
			return item.ID, nil
		}
	}

	description = strings.TrimSpace(description)
	var descriptionPtr *string
	if description != "" {
		descriptionPtr = &description
	}

	item := &Equipment{
		Name:        name,
		Description: descriptionPtr,
	}

	if err := h.service.CreateEquipment(r.Context(), item); err != nil {
		return 0, err
	}

	return item.ID, nil
}

func (h *Handler) UpdateVenueEquipment(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	currentUser, ok := h.requireAdmin(w, r)
	if !ok {
		return
	}

	id, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid venue equipment id"})
		return
	}

	existing, err := h.service.GetVenueEquipmentByID(r.Context(), id)
	if err != nil {
		h.log.WithError(err).Error("get venue equipment failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	var req updateVenueEquipmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json body"})
		return
	}

	equipmentID := existing.EquipmentID
	if req.EquipmentID > 0 || strings.TrimSpace(req.Name) != "" {
		equipmentID, err = h.resolveEquipmentID(r, req.EquipmentID, req.Name, req.Description)
		if err != nil {
			h.log.WithError(err).Error("resolve equipment failed")
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
	}

	isAvailable := existing.IsAvailable
	if req.IsAvailable != nil {
		isAvailable = *req.IsAvailable
	}

	notes := strings.TrimSpace(req.Notes)
	var notesPtr *string
	if notes != "" {
		notesPtr = &notes
	}

	link := &VenueEquipment{
		ID:          id,
		VenueID:     existing.VenueID,
		EquipmentID: equipmentID,
		IsAvailable: isAvailable,
		Notes:       notesPtr,
	}

	if err := h.service.UpdateVenueEquipment(r.Context(), link); err != nil {
		h.log.WithError(err).Error("update venue equipment failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	if req.Price != nil {
		changedBy := currentUser.ID
		if _, err := h.service.ChangeVenueEquipmentPrice(r.Context(), id, *req.Price, time.Now(), &changedBy, nil); err != nil {
			h.log.WithError(err).Error("change venue equipment price failed")
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{"message": "venue equipment updated", "id": id})
}

func (h *Handler) DeleteVenueEquipment(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if _, ok := h.requireAdmin(w, r); !ok {
		return
	}

	id, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid venue equipment id"})
		return
	}

	if err := h.service.DeleteVenueEquipment(r.Context(), id); err != nil {
		h.log.WithError(err).Error("delete venue equipment failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"message": fmt.Sprintf("venue equipment %d deleted", id)})
}

func (h *Handler) ListVenueEquipmentPriceHistory(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid venue equipment id"})
		return
	}

	items, err := h.service.ListVenueEquipmentPriceHistory(r.Context(), id)
	if err != nil {
		h.log.WithError(err).Error("list venue equipment prices failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) ChangeVenueEquipmentPrice(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	currentUser, ok := h.requireAdmin(w, r)
	if !ok {
		return
	}

	id, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid venue equipment id"})
		return
	}

	var req changeVenueEquipmentPriceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json body"})
		return
	}

	effectiveFrom := time.Now()
	if strings.TrimSpace(req.EffectiveFrom) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(req.EffectiveFrom))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "effective_from must be RFC3339"})
			return
		}
		effectiveFrom = parsed
	}

	comment := strings.TrimSpace(req.Comment)
	var commentPtr *string
	if comment != "" {
		commentPtr = &comment
	}

	changedBy := currentUser.ID
	price, err := h.service.ChangeVenueEquipmentPrice(r.Context(), id, req.Price, effectiveFrom, &changedBy, commentPtr)
	if err != nil {
		h.log.WithError(err).Error("change venue equipment price failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, price)
}
