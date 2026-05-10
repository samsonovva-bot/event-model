package venue

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	authsession "myapp/internal/auth_session"
	eventequipment "myapp/internal/events/equipment"
	"myapp/internal/users"
	"myapp/pkg/logger"

	"github.com/julienschmidt/httprouter"
)

const authCookieName = "auth_session"

type Handler struct {
	service          *Service
	equipmentService *eventequipment.Service
	userService      users.Service
	sessionService   *authsession.Service
	log              *logger.Logger
}

type createVenueEquipmentRequest struct {
	EquipmentID int64   `json:"equipment_id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Notes       string  `json:"notes"`
}

type createVenueRequest struct {
	Name      string                        `json:"name"`
	Address   string                        `json:"address"`
	Area      float64                       `json:"area"`
	Capacity  int                           `json:"capacity"`
	Notes     string                        `json:"notes"`
	Equipment []createVenueEquipmentRequest `json:"equipment"`
}

type updateVenueRequest struct {
	Name     string  `json:"name"`
	Address  string  `json:"address"`
	Area     float64 `json:"area"`
	Capacity int     `json:"capacity"`
	Notes    string  `json:"notes"`
}

type changeVenuePriceRequest struct {
	PricePerHour  float64 `json:"price_per_hour"`
	Deposit       float64 `json:"deposit"`
	RentHours     float64 `json:"rent_hours"`
	EffectiveFrom string  `json:"effective_from"`
	Comment       string  `json:"comment"`
}

func NewHandler(service *Service, equipmentService *eventequipment.Service, userService users.Service, sessionService *authsession.Service, log *logger.Logger) *Handler {
	return &Handler{
		service:          service,
		equipmentService: equipmentService,
		userService:      userService,
		sessionService:   sessionService,
		log: log.
			GetLoggerWithField("layer", "handler").
			GetLoggerWithField("domain", "events").
			GetLoggerWithField("module", "venue"),
	}
}

func (h *Handler) Register(router *httprouter.Router) {
	router.GET("/venues/items", h.ListVenues)
	router.GET("/venues/items/:id", h.GetVenueByID)
	router.POST("/venues/items", h.CreateVenue)
	router.PUT("/venues/items/:id", h.UpdateVenue)
	router.DELETE("/venues/items/:id", h.DeleteVenue)

	router.GET("/venues/items/:id/prices", h.ListVenuePriceHistory)
	router.POST("/venues/items/:id/prices", h.ChangeVenuePrice)
	router.PUT("/venue-prices/:id", h.UpdateVenuePrice)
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

func (h *Handler) canManageVenue(w http.ResponseWriter, r *http.Request, venueID int64) (*users.User, bool) {
	currentUser, err := h.currentUser(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
		return nil, false
	}

	if strings.ToLower(strings.TrimSpace(string(currentUser.Role))) == "admin" {
		return currentUser, true
	}

	item, err := h.service.GetVenueByID(r.Context(), venueID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return nil, false
	}

	if item.CreatedBy != currentUser.ID {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "forbidden"})
		return nil, false
	}

	return currentUser, true
}

func (h *Handler) ListVenues(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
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

	items, err := h.service.ListVenues(r.Context(), limit, offset)
	if err != nil {
		h.log.WithError(err).Error("list venues failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) GetVenueByID(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid venue id"})
		return
	}

	item, err := h.service.GetVenueByID(r.Context(), id)
	if err != nil {
		h.log.WithError(err).Error("get venue failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) CreateVenue(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	currentUser, err := h.currentUser(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
		return
	}

	var req createVenueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json body"})
		return
	}

	notes := strings.TrimSpace(req.Notes)
	var notesPtr *string
	if notes != "" {
		notesPtr = &notes
	}

	item := &Venue{
		Name:      strings.TrimSpace(req.Name),
		Address:   strings.TrimSpace(req.Address),
		Area:      req.Area,
		Capacity:  req.Capacity,
		Notes:     notesPtr,
		CreatedBy: currentUser.ID,
	}

	if err := h.service.CreateVenue(r.Context(), item); err != nil {
		h.log.WithError(err).Error("create venue failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	if len(req.Equipment) > 0 {
		if err := h.createVenueEquipment(r, currentUser.ID, item.ID, req.Equipment); err != nil {
			h.log.WithError(err).Error("create venue equipment failed")
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
	}

	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) createVenueEquipment(r *http.Request, userID, venueID int64, inputs []createVenueEquipmentRequest) error {
	existingEquipment, err := h.equipmentService.ListEquipment(r.Context(), 500, 0)
	if err != nil {
		return err
	}

	equipmentByName := make(map[string]*eventequipment.Equipment, len(existingEquipment))
	for _, item := range existingEquipment {
		if item == nil {
			continue
		}
		equipmentByName[strings.ToLower(strings.TrimSpace(item.Name))] = item
	}

	for _, input := range inputs {
		equipmentID := input.EquipmentID
		name := strings.TrimSpace(input.Name)

		if equipmentID <= 0 {
			existing := equipmentByName[strings.ToLower(name)]
			if existing != nil {
				equipmentID = existing.ID
			} else {
				description := strings.TrimSpace(input.Description)
				var descriptionPtr *string
				if description != "" {
					descriptionPtr = &description
				}

				equipment := &eventequipment.Equipment{
					Name:        name,
					Description: descriptionPtr,
				}

				if err := h.equipmentService.CreateEquipment(r.Context(), equipment); err != nil {
					return err
				}

				equipmentID = equipment.ID
			}
		}

		notes := strings.TrimSpace(input.Notes)
		var notesPtr *string
		if notes != "" {
			notesPtr = &notes
		}

		link := &eventequipment.VenueEquipment{
			VenueID:     venueID,
			EquipmentID: equipmentID,
			IsAvailable: true,
			Notes:       notesPtr,
		}

		if err := h.equipmentService.CreateVenueEquipment(r.Context(), link); err != nil {
			return err
		}

		changedBy := userID
		price := &eventequipment.VenueEquipmentPriceHistory{
			VenueEquipmentID: link.ID,
			Price:            input.Price,
			EffectiveFrom:    time.Now(),
			ChangedBy:        &changedBy,
		}

		if err := h.equipmentService.CreateVenueEquipmentPrice(r.Context(), price); err != nil {
			return err
		}
	}

	return nil
}

func (h *Handler) UpdateVenue(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid venue id"})
		return
	}

	if _, ok := h.canManageVenue(w, r, id); !ok {
		return
	}

	var req updateVenueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json body"})
		return
	}

	notes := strings.TrimSpace(req.Notes)
	var notesPtr *string
	if notes != "" {
		notesPtr = &notes
	}

	item := &Venue{
		ID:       id,
		Name:     strings.TrimSpace(req.Name),
		Address:  strings.TrimSpace(req.Address),
		Area:     req.Area,
		Capacity: req.Capacity,
		Notes:    notesPtr,
	}

	if err := h.service.UpdateVenue(r.Context(), item); err != nil {
		h.log.WithError(err).Error("update venue failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"message": "venue updated", "id": id})
}

func (h *Handler) DeleteVenue(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid venue id"})
		return
	}

	if _, ok := h.canManageVenue(w, r, id); !ok {
		return
	}

	if err := h.service.DeleteVenue(r.Context(), id); err != nil {
		h.log.WithError(err).Error("delete venue failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"message": fmt.Sprintf("venue %d deleted", id)})
}

func (h *Handler) ListVenuePriceHistory(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid venue id"})
		return
	}

	items, err := h.service.ListVenuePriceHistory(r.Context(), id)
	if err != nil {
		h.log.WithError(err).Error("list venue prices failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) ChangeVenuePrice(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid venue id"})
		return
	}

	currentUser, ok := h.canManageVenue(w, r, id)
	if !ok {
		return
	}

	var req changeVenuePriceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json body"})
		return
	}

	effectiveFrom := time.Now()
	if strings.TrimSpace(req.EffectiveFrom) != "" {
		parsed, err := parseVenueDateTime(strings.TrimSpace(req.EffectiveFrom))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "effective_from must be DD.MM.YYYY, YYYY-MM-DD or RFC3339"})
			return
		}
		effectiveFrom = parsed
	}

	if req.RentHours < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "rent_hours must be non-negative"})
		return
	}

	comment := strings.TrimSpace(req.Comment)
	var commentPtr *string
	if comment != "" {
		commentPtr = &comment
	}

	changedBy := currentUser.ID

	if req.RentHours > 0 {
		effectiveTo := effectiveFrom.Add(time.Duration(req.RentHours * float64(time.Hour)))
		item := &VenuePriceHistory{
			VenueID:       id,
			PricePerHour:  req.PricePerHour,
			Deposit:       req.Deposit,
			RentHours:     req.RentHours,
			EffectiveFrom: effectiveFrom,
			EffectiveTo:   &effectiveTo,
			Comment:       commentPtr,
			ChangedBy:     &changedBy,
		}

		if err := h.service.CreateVenuePrice(r.Context(), item); err != nil {
			h.log.WithError(err).Error("create venue price history failed")
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}

		writeJSON(w, http.StatusCreated, item)
		return
	}

	price, err := h.service.ChangeVenuePrice(
		r.Context(),
		id,
		req.PricePerHour,
		req.Deposit,
		effectiveFrom,
		&changedBy,
		commentPtr,
	)
	if err != nil {
		h.log.WithError(err).Error("change venue price failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, price)
}

func (h *Handler) UpdateVenuePrice(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid venue price id"})
		return
	}

	existing, err := h.service.GetVenuePriceByID(r.Context(), id)
	if err != nil {
		h.log.WithError(err).Error("get venue price failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	currentUser, ok := h.canManageVenue(w, r, existing.VenueID)
	if !ok {
		return
	}

	var req changeVenuePriceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json body"})
		return
	}

	effectiveFrom := existing.EffectiveFrom
	if strings.TrimSpace(req.EffectiveFrom) != "" {
		parsed, err := parseVenueDateTime(strings.TrimSpace(req.EffectiveFrom))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "effective_from must be DD.MM.YYYY, YYYY-MM-DD or RFC3339"})
			return
		}
		effectiveFrom = parsed
	}

	if req.RentHours < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "rent_hours must be non-negative"})
		return
	}

	comment := strings.TrimSpace(req.Comment)
	var commentPtr *string
	if comment != "" {
		commentPtr = &comment
	}

	changedBy := currentUser.ID
	var effectiveTo *time.Time
	if req.RentHours > 0 {
		calculated := effectiveFrom.Add(time.Duration(req.RentHours * float64(time.Hour)))
		effectiveTo = &calculated
	}

	item := &VenuePriceHistory{
		ID:            id,
		VenueID:       existing.VenueID,
		PricePerHour:  req.PricePerHour,
		Deposit:       req.Deposit,
		RentHours:     req.RentHours,
		EffectiveFrom: effectiveFrom,
		EffectiveTo:   effectiveTo,
		Comment:       commentPtr,
		ChangedBy:     &changedBy,
	}

	if err := h.service.UpdateVenuePrice(r.Context(), item); err != nil {
		h.log.WithError(err).Error("update venue price failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func parseVenueDateTime(value string) (time.Time, error) {
	if parsed, err := time.Parse("02.01.2006", value); err == nil {
		return parsed, nil
	}

	if parsed, err := time.Parse("2006-01-02", value); err == nil {
		return parsed, nil
	}

	return time.Parse(time.RFC3339, value)
}
