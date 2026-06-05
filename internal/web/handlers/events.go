package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"myapp/internal/events/common"
	equipmentdomain "myapp/internal/events/equipment"
	eventdomain "myapp/internal/events/event"
	"myapp/internal/events/menu"
	venuedomain "myapp/internal/events/venue"
	functionmodule "myapp/internal/function_module"

	"github.com/julienschmidt/httprouter"
)

const (
	eventDateLayout        = "2006-01-02"
	eventDateDisplayLayout = "02.01.2006"
)

type createEventRequest struct {
	Name              string                               `json:"name"`
	VenueID           int64                                `json:"venue_id"`
	RentDate          string                               `json:"rent_date"`
	RentHours         float64                              `json:"rent_hours"`
	PricePerHour      float64                              `json:"price_per_hour"`
	Deposit           float64                              `json:"deposit"`
	Population        int                                  `json:"population"`
	TeamCount         int                                  `json:"team_members_count"`
	PricingMinGuests  int                                  `json:"pricing_min_guests"`
	MenuItemIDs       []int64                              `json:"menu_item_ids"`
	MenuQuantities    []eventMenuQuantityRequest           `json:"menu_quantities"`
	Equipment         []eventEquipmentRequest              `json:"equipment"`
	MenuActuals       []eventMenuActualRequest             `json:"menu_actuals"`
	IngredientActuals []eventIngredientActualRequest       `json:"ingredient_actuals"`
	CategoryPlans     []functionmodule.CategoryPlanInput   `json:"category_plans"`
	AdditionalCosts   []functionmodule.AdditionalCostInput `json:"additional_costs"`
}

type calculateEventRequest struct {
	EventID           int64                                `json:"event_id"`
	Name              string                               `json:"name"`
	VenueID           int64                                `json:"venue_id"`
	RentDate          string                               `json:"rent_date"`
	RentHours         float64                              `json:"rent_hours"`
	PricePerHour      float64                              `json:"price_per_hour"`
	Deposit           float64                              `json:"deposit"`
	Population        int                                  `json:"population"`
	TeamCount         int                                  `json:"team_members_count"`
	PricingMinGuests  int                                  `json:"pricing_min_guests"`
	MenuItemIDs       []int64                              `json:"menu_item_ids"`
	MenuQuantities    []eventMenuQuantityRequest           `json:"menu_quantities"`
	Equipment         []eventEquipmentRequest              `json:"equipment"`
	MenuActuals       []eventMenuActualRequest             `json:"menu_actuals"`
	IngredientActuals []eventIngredientActualRequest       `json:"ingredient_actuals"`
	CategoryPlans     []functionmodule.CategoryPlanInput   `json:"category_plans"`
	AdditionalCosts   []functionmodule.AdditionalCostInput `json:"additional_costs"`
}

type eventEquipmentRequest struct {
	VenueEquipmentID int64 `json:"venue_equipment_id"`
	Quantity         int   `json:"quantity"`
}

type eventMenuQuantityRequest struct {
	MenuItemID int64   `json:"menu_item_id"`
	Quantity   float64 `json:"quantity"`
}

type eventMenuActualRequest struct {
	MenuItemID      int64   `json:"menu_item_id"`
	ActualUnitPrice float64 `json:"actual_unit_price"`
	Description     string  `json:"description"`
}

type eventIngredientActualRequest struct {
	MenuItemID      int64   `json:"menu_item_id"`
	IngredientID    int64   `json:"ingredient_id"`
	ActualUnitPrice float64 `json:"actual_unit_price"`
	Description     string  `json:"description"`
}

type eventPageData struct {
	item                   *eventdomain.Event
	eventVenue             *venuedomain.EventVenue
	eventMenuItems         []*eventdomain.EventMenuItem
	eventEquipment         []*equipmentdomain.EventVenueEquipment
	eventIngredientActuals map[string]*eventdomain.EventItemIngredient
	venues                 []*venuedomain.Venue
	menuItems              []*menu.MenuItem
	categories             []*menu.MenuCategory
	selectedMenu           map[int64]bool
	selectedVenueID        int64
}

func parseEventDate(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, errors.New("empty event date")
	}

	for _, layout := range []string{eventDateDisplayLayout, eventDateLayout, time.RFC3339} {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed, nil
		}
	}

	return time.Time{}, errors.New("invalid event date")
}

func eventIngredientActualKey(menuItemID int64, ingredientID int64) string {
	return strconv.FormatInt(menuItemID, 10) + "_" + strconv.FormatInt(ingredientID, 10)
}

func (h *handler) ShowEventCreate(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	currentUser, err := h.currentUser(r)
	if err != nil {
		h.logger.WithError(err).Warn("failed to load current user from auth cookie")
		http.Redirect(w, r, loginURL, http.StatusSeeOther)
		return
	}

	venues, err := h.venueService.ListVenues(r.Context(), 500, 0)
	if err != nil {
		h.logger.WithError(err).Error("failed to load venues for event create")
		venues = []*venuedomain.Venue{}
	}

	menuItems, err := h.menuService.ListMenuItems(r.Context(), 500, 0)
	if err != nil {
		h.logger.WithError(err).Error("failed to load menu items for event create")
		menuItems = []*menu.MenuItem{}
	}

	categories, err := h.menuService.ListMenuCategories(r.Context(), 100, 0)
	if err != nil {
		h.logger.WithError(err).Error("failed to load categories for event create")
		categories = []*menu.MenuCategory{}
	}

	selectedVenueID, _ := strconv.ParseInt(r.URL.Query().Get("venue_id"), 10, 64)

	h.render(w, http.StatusOK, "event_create.gohtml", TemplateData{
		Title:         "Создание мероприятия",
		Page:          "events",
		IsAuthorized:  true,
		IsAdmin:       strings.ToLower(strings.TrimSpace(string(currentUser.Role))) == "admin",
		Venues:        venues,
		MenuItems:     buildMenuItemViews(r.Context(), menuItems, categories, nil, h.menuService),
		Categories:    categories,
		SelectedVenue: selectedVenueID,
	})
}

func (h *handler) CreateEventFromWizard(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	currentUser, err := h.currentUser(r)
	if err != nil {
		writeWebJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
		return
	}

	var req createEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json body"})
		return
	}

	eventDate, err := parseEventDate(req.RentDate)
	if err != nil {
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": "Укажи дату аренды."})
		return
	}

	if req.VenueID <= 0 {
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": "Выбери площадку."})
		return
	}
	if req.RentHours <= 0 {
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": "Время аренды должно быть больше 0."})
		return
	}
	if req.PricePerHour < 0 || req.Deposit < 0 {
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": "Стоимость и залог не могут быть отрицательными."})
		return
	}
	if req.Population < 0 {
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": "Расчетное число посетителей не может быть отрицательным."})
		return
	}
	if req.TeamCount < 0 {
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": "Число членов команды не может быть отрицательным."})
		return
	}
	if req.PricingMinGuests < 0 {
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": "Минимальное число гостей не может быть отрицательным."})
		return
	}
	if len(req.MenuItemIDs) == 0 {
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": "Выбери хотя бы одну позицию меню."})
		return
	}
	for _, item := range req.Equipment {
		if item.VenueEquipmentID <= 0 || item.Quantity <= 0 {
			writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": "Оборудование указано некорректно."})
			return
		}
	}

	calculationInput, err := h.calculationInputFromPreviewRequest(r, calculateEventRequest{
		Name:             req.Name,
		VenueID:          req.VenueID,
		RentDate:         req.RentDate,
		RentHours:        req.RentHours,
		PricePerHour:     req.PricePerHour,
		Deposit:          req.Deposit,
		Population:       req.Population,
		TeamCount:        req.TeamCount,
		PricingMinGuests: req.PricingMinGuests,
		MenuItemIDs:      req.MenuItemIDs,
		MenuQuantities:   req.MenuQuantities,
		Equipment:        req.Equipment,
		CategoryPlans:    req.CategoryPlans,
		AdditionalCosts:  req.AdditionalCosts,
	})
	if err != nil {
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	calculationResult, err := functionmodule.CalculateEvent(calculationInput)
	if err != nil {
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	selectedVenue, err := h.venueService.GetVenueByID(r.Context(), req.VenueID)
	if err != nil {
		h.logger.WithError(err).Error("get selected venue failed")
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": "Не удалось найти площадку."})
		return
	}

	eventName := strings.TrimSpace(req.Name)
	if eventName == "" {
		eventName = "Новое мероприятие"
	}

	item := &eventdomain.Event{
		Name:             eventName,
		EventDate:        eventDate,
		AuthorID:         currentUser.ID,
		Population:       req.Population,
		TeamCount:        req.TeamCount,
		PricingMinGuests: calculationResult.PricingMinGuests,
		IsPublic:         false,
	}

	if err := h.eventService.CreateEvent(r.Context(), item); err != nil {
		h.logger.WithError(err).Error("create event failed")
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	if err := h.createEventDetails(r, item.ID, selectedVenue, eventDate, req); err != nil {
		h.logger.WithError(err).Error("create event details failed")
		_ = h.eventService.DeleteEvent(r.Context(), item.ID)
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if err := h.updateEventMenuSnapshotsFromResult(r.Context(), item.ID, calculationResult); err != nil {
		h.logger.WithError(err).Error("event calculation snapshot update failed after create")
		_ = h.eventService.DeleteEvent(r.Context(), item.ID)
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeWebJSON(w, http.StatusCreated, map[string]any{
		"id":           item.ID,
		"redirect_url": "/events/view/" + strconv.FormatInt(item.ID, 10),
	})
}

func (h *handler) CalculateEventPreview(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	currentUser, err := h.currentUser(r)
	if err != nil {
		writeWebJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
		return
	}

	var req calculateEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json body"})
		return
	}

	if req.EventID > 0 && len(req.MenuItemIDs) == 0 && req.VenueID == 0 {
		item, err := h.eventService.GetEventByID(r.Context(), req.EventID)
		if err != nil || item.AuthorID != currentUser.ID {
			writeWebJSON(w, http.StatusNotFound, map[string]any{"error": "event not found"})
			return
		}

		result, err := h.calculationInput.CalculateEvent(r.Context(), req.EventID, functionmodule.BuildEventInputOptions{
			CategoryPlans:   req.CategoryPlans,
			AdditionalCosts: req.AdditionalCosts,
		})
		if err != nil {
			writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}

		writeWebJSON(w, http.StatusOK, calculationResponse(result))
		return
	}

	if req.EventID > 0 {
		item, err := h.eventService.GetEventByID(r.Context(), req.EventID)
		if err != nil || item.AuthorID != currentUser.ID {
			writeWebJSON(w, http.StatusNotFound, map[string]any{"error": "event not found"})
			return
		}
	}

	input, err := h.calculationInputFromPreviewRequest(r, req)
	if err != nil {
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	result, err := functionmodule.CalculateEvent(input)
	if err != nil {
		writeWebJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	writeWebJSON(w, http.StatusOK, calculationResponse(result))
}

func (h *handler) createEventDetails(
	r *http.Request,
	eventID int64,
	selectedVenue *venuedomain.Venue,
	eventDate time.Time,
	req createEventRequest,
) error {
	eventVenue := &venuedomain.EventVenue{
		EventID:              eventID,
		VenueID:              selectedVenue.ID,
		RentDate:             eventDate,
		RentHours:            req.RentHours,
		AreaSnapshot:         selectedVenue.Area,
		CapacitySnapshot:     selectedVenue.Capacity,
		PricePerHourSnapshot: req.PricePerHour,
		DepositSnapshot:      req.Deposit,
	}

	if err := h.venueService.CreateEventVenue(r.Context(), eventVenue); err != nil {
		return err
	}

	if err := h.createEventVenueEquipment(r, eventVenue.ID, selectedVenue.ID, req.Equipment); err != nil {
		return err
	}

	seen := make(map[int64]struct{}, len(req.MenuItemIDs))
	for _, menuItemID := range req.MenuItemIDs {
		if menuItemID <= 0 {
			return common.ErrMenuItemIDInvalid
		}
		if _, ok := seen[menuItemID]; ok {
			continue
		}
		seen[menuItemID] = struct{}{}

		menuItem, err := h.menuService.GetMenuItemByID(r.Context(), menuItemID)
		if err != nil {
			return err
		}

		link := &eventdomain.EventMenuItem{
			EventID:          eventID,
			MenuItemID:       menuItem.ID,
			PlannedQuantity:  0,
			ActualQuantity:   0,
			PlannedUnitPrice: menuItem.CurrentPrice,
			ActualUnitPrice:  0,
			ActualTotalPrice: 0,
		}

		if err := h.eventService.CreateEventMenuItem(r.Context(), link); err != nil {
			return err
		}
	}

	return nil
}

func (h *handler) createEventVenueEquipment(
	r *http.Request,
	eventVenueID int64,
	venueID int64,
	inputs []eventEquipmentRequest,
) error {
	if len(inputs) == 0 {
		return nil
	}

	venueEquipment, err := h.equipmentService.ListVenueEquipment(r.Context(), venueID)
	if err != nil {
		return err
	}

	byID := make(map[int64]*equipmentdomain.VenueEquipment, len(venueEquipment))
	for _, item := range venueEquipment {
		if item != nil {
			byID[item.ID] = item
		}
	}

	seen := make(map[int64]struct{}, len(inputs))
	for _, input := range inputs {
		if input.VenueEquipmentID <= 0 || input.Quantity <= 0 {
			return common.ErrInvalidArgument
		}
		if _, ok := seen[input.VenueEquipmentID]; ok {
			continue
		}
		seen[input.VenueEquipmentID] = struct{}{}

		venueEquipmentItem := byID[input.VenueEquipmentID]
		if venueEquipmentItem == nil || !venueEquipmentItem.IsAvailable {
			return common.ErrVenueEquipmentIDInvalid
		}

		priceSnapshot := 0.0
		price, err := h.equipmentService.GetCurrentVenueEquipmentPrice(r.Context(), venueEquipmentItem.ID)
		if err != nil && !errors.Is(err, common.ErrNotFound) {
			return err
		}
		if price != nil {
			priceSnapshot = price.Price
		}

		item := &equipmentdomain.EventVenueEquipment{
			EventVenueID:  eventVenueID,
			EquipmentID:   venueEquipmentItem.EquipmentID,
			Quantity:      input.Quantity,
			PriceSnapshot: priceSnapshot,
			TotalPrice:    priceSnapshot * float64(input.Quantity),
		}

		if err := h.equipmentService.CreateEventVenueEquipment(r.Context(), item); err != nil {
			return err
		}
	}

	return nil
}

func (h *handler) syncEventVenueEquipment(
	r *http.Request,
	eventVenueID int64,
	venueID int64,
	existing []*equipmentdomain.EventVenueEquipment,
	inputs []eventEquipmentRequest,
) error {
	selected := make(map[int64]eventEquipmentRequest, len(inputs))
	for _, input := range inputs {
		if input.VenueEquipmentID <= 0 || input.Quantity <= 0 {
			return common.ErrInvalidArgument
		}
		selected[input.VenueEquipmentID] = input
	}

	venueEquipment, err := h.equipmentService.ListVenueEquipment(r.Context(), venueID)
	if err != nil {
		return err
	}

	venueEquipmentByID := make(map[int64]*equipmentdomain.VenueEquipment, len(venueEquipment))
	venueEquipmentIDByEquipmentID := make(map[int64]int64, len(venueEquipment))
	for _, item := range venueEquipment {
		if item == nil {
			continue
		}
		venueEquipmentByID[item.ID] = item
		venueEquipmentIDByEquipmentID[item.EquipmentID] = item.ID
	}

	existingByVenueEquipmentID := make(map[int64]*equipmentdomain.EventVenueEquipment, len(existing))
	for _, item := range existing {
		if item == nil {
			continue
		}
		venueEquipmentID := venueEquipmentIDByEquipmentID[item.EquipmentID]
		if venueEquipmentID == 0 {
			if err := h.equipmentService.DeleteEventVenueEquipment(r.Context(), item.ID); err != nil {
				return err
			}
			continue
		}
		existingByVenueEquipmentID[venueEquipmentID] = item
		if _, ok := selected[venueEquipmentID]; !ok {
			if err := h.equipmentService.DeleteEventVenueEquipment(r.Context(), item.ID); err != nil {
				return err
			}
		}
	}

	for venueEquipmentID, input := range selected {
		venueEquipmentItem := venueEquipmentByID[venueEquipmentID]
		if venueEquipmentItem == nil || !venueEquipmentItem.IsAvailable {
			return common.ErrVenueEquipmentIDInvalid
		}

		priceSnapshot := 0.0
		price, err := h.equipmentService.GetCurrentVenueEquipmentPrice(r.Context(), venueEquipmentItem.ID)
		if err != nil && !errors.Is(err, common.ErrNotFound) {
			return err
		}
		if price != nil {
			priceSnapshot = price.Price
		}

		if existingItem := existingByVenueEquipmentID[venueEquipmentID]; existingItem != nil {
			existingItem.EventVenueID = eventVenueID
			existingItem.EquipmentID = venueEquipmentItem.EquipmentID
			existingItem.Quantity = input.Quantity
			existingItem.PriceSnapshot = priceSnapshot
			existingItem.TotalPrice = priceSnapshot * float64(input.Quantity)
			if err := h.equipmentService.UpdateEventVenueEquipment(r.Context(), existingItem); err != nil {
				return err
			}
			continue
		}

		item := &equipmentdomain.EventVenueEquipment{
			EventVenueID:  eventVenueID,
			EquipmentID:   venueEquipmentItem.EquipmentID,
			Quantity:      input.Quantity,
			PriceSnapshot: priceSnapshot,
			TotalPrice:    priceSnapshot * float64(input.Quantity),
		}
		if err := h.equipmentService.CreateEventVenueEquipment(r.Context(), item); err != nil {
			return err
		}
	}

	return nil
}

func (h *handler) ShowEventCreated(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	currentUser, err := h.currentUser(r)
	if err != nil {
		http.Redirect(w, r, loginURL, http.StatusSeeOther)
		return
	}

	id, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}

	data, err := h.loadEventPageData(r, id, currentUser.ID)
	if err != nil {
		if errors.Is(err, common.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		h.logger.WithError(err).Error("get event failed")
		http.Error(w, "event load error", http.StatusInternalServerError)
		return
	}

	isEdit := strings.TrimSpace(r.URL.Query().Get("edit")) == "1"
	isActualCosts := !isEdit && strings.TrimSpace(r.URL.Query().Get("actual")) == "1"
	h.renderEventPage(w, r, data, isEdit, isActualCosts, "")
}

func (h *handler) UpdateEventFromPage(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	currentUser, err := h.currentUser(r)
	if err != nil {
		http.Redirect(w, r, loginURL, http.StatusSeeOther)
		return
	}

	id, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}

	data, err := h.loadEventPageData(r, id, currentUser.ID)
	if err != nil {
		if errors.Is(err, common.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		h.logger.WithError(err).Error("load event for update failed")
		http.Error(w, "event load error", http.StatusInternalServerError)
		return
	}

	if err := r.ParseForm(); err != nil {
		h.renderEventPage(w, r, data, true, false, "Не удалось прочитать форму.")
		return
	}

	if strings.TrimSpace(r.FormValue("form_mode")) == "actual_costs" {
		h.updateEventActualCostsFromPage(w, r, id, data)
		return
	}

	updateReq, err := h.eventRequestFromForm(r)
	if err != nil {
		h.renderEventPage(w, r, data, true, false, err.Error())
		return
	}

	selectedVenue, err := h.venueService.GetVenueByID(r.Context(), updateReq.VenueID)
	if err != nil {
		h.renderEventPage(w, r, data, true, false, "Не удалось найти площадку.")
		return
	}

	data.item.Name = strings.TrimSpace(updateReq.Name)
	if data.item.Name == "" {
		data.item.Name = "Новое мероприятие"
	}
	data.item.EventDate = updateReq.rentDate
	data.item.Population = updateReq.Population
	data.item.TeamCount = updateReq.TeamCount
	data.item.PricingMinGuests = functionmodule.ResolvePricingMinimumGuests(updateReq.Population, updateReq.PricingMinGuests)

	if err := h.eventService.UpdateEvent(r.Context(), data.item); err != nil {
		h.logger.WithError(err).Error("update event failed")
		h.renderEventPage(w, r, data, true, false, err.Error())
		return
	}

	if data.eventVenue == nil {
		data.eventVenue = &venuedomain.EventVenue{
			EventID: id,
		}
	}

	data.eventVenue.VenueID = selectedVenue.ID
	data.eventVenue.RentDate = updateReq.rentDate
	data.eventVenue.RentHours = updateReq.RentHours
	data.eventVenue.AreaSnapshot = selectedVenue.Area
	data.eventVenue.CapacitySnapshot = selectedVenue.Capacity
	data.eventVenue.PricePerHourSnapshot = updateReq.PricePerHour
	data.eventVenue.DepositSnapshot = updateReq.Deposit

	if data.eventVenue.ID > 0 {
		err = h.venueService.UpdateEventVenue(r.Context(), data.eventVenue)
	} else {
		err = h.venueService.CreateEventVenue(r.Context(), data.eventVenue)
	}
	if err != nil {
		h.logger.WithError(err).Error("update event venue failed")
		h.renderEventPage(w, r, data, true, false, err.Error())
		return
	}

	if err := h.syncEventMenuItems(r, id, data.eventMenuItems, updateReq.MenuItemIDs); err != nil {
		h.logger.WithError(err).Error("sync event menu items failed")
		h.renderEventPage(w, r, data, true, false, err.Error())
		return
	}
	if err := h.syncEventVenueEquipment(r, data.eventVenue.ID, updateReq.VenueID, data.eventEquipment, updateReq.Equipment); err != nil {
		h.logger.WithError(err).Error("sync event venue equipment failed")
		h.renderEventPage(w, r, data, true, false, err.Error())
		return
	}

	calculationInput, err := h.calculationInputFromPreviewRequest(r, calculateEventRequest{
		EventID:           id,
		Name:              updateReq.Name,
		VenueID:           updateReq.VenueID,
		RentDate:          updateReq.RentDate,
		RentHours:         updateReq.RentHours,
		PricePerHour:      updateReq.PricePerHour,
		Deposit:           updateReq.Deposit,
		Population:        updateReq.Population,
		TeamCount:         updateReq.TeamCount,
		PricingMinGuests:  updateReq.PricingMinGuests,
		Equipment:         updateReq.Equipment,
		MenuItemIDs:       updateReq.MenuItemIDs,
		MenuQuantities:    updateReq.MenuQuantities,
		MenuActuals:       updateReq.MenuActuals,
		IngredientActuals: updateReq.IngredientActuals,
		CategoryPlans:     updateReq.CategoryPlans,
		AdditionalCosts:   updateReq.AdditionalCosts,
	})
	if err != nil {
		h.renderEventPage(w, r, data, true, false, err.Error())
		return
	}
	calculationResult, err := functionmodule.CalculateEvent(calculationInput)
	if err != nil {
		h.renderEventPage(w, r, data, true, false, err.Error())
		return
	}
	if data.item.PricingMinGuests != calculationResult.PricingMinGuests {
		data.item.PricingMinGuests = calculationResult.PricingMinGuests
		if err := h.eventService.UpdateEvent(r.Context(), data.item); err != nil {
			h.logger.WithError(err).Error("update event pricing minimum guests failed")
			h.renderEventPage(w, r, data, true, false, err.Error())
			return
		}
	}
	if err := h.updateEventMenuSnapshotsFromResult(r.Context(), id, calculationResult); err != nil {
		h.logger.WithError(err).Error("event calculation snapshot update failed after update")
		h.renderEventPage(w, r, data, true, false, err.Error())
		return
	}
	if err := h.applyEventMenuActuals(r.Context(), id, updateReq.MenuActuals); err != nil {
		h.logger.WithError(err).Error("event actual menu update failed")
		h.renderEventPage(w, r, data, true, false, err.Error())
		return
	}
	if err := h.applyEventIngredientActuals(r.Context(), id, updateReq.IngredientActuals); err != nil {
		h.logger.WithError(err).Error("event actual ingredient update failed")
		h.renderEventPage(w, r, data, true, false, err.Error())
		return
	}

	http.Redirect(w, r, "/events/view/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

func (h *handler) updateEventActualCostsFromPage(w http.ResponseWriter, r *http.Request, eventID int64, data *eventPageData) {
	if err := h.updateEventMenuCalculationSnapshots(r.Context(), eventID); err != nil {
		h.logger.WithError(err).Error("event calculation snapshot update failed before actual costs")
		h.renderEventPage(w, r, data, false, true, err.Error())
		return
	}
	if err := h.applyEventMenuActuals(r.Context(), eventID, menuActualsFromForm(r)); err != nil {
		h.logger.WithError(err).Error("event actual menu update failed")
		h.renderEventPage(w, r, data, false, true, err.Error())
		return
	}
	if err := h.applyEventIngredientActuals(r.Context(), eventID, ingredientActualsFromForm(r)); err != nil {
		h.logger.WithError(err).Error("event actual ingredient update failed")
		h.renderEventPage(w, r, data, false, true, err.Error())
		return
	}
	if err := h.updateEventMenuCalculationSnapshots(r.Context(), eventID); err != nil {
		h.logger.WithError(err).Error("event calculation snapshot update failed after actual costs")
		h.renderEventPage(w, r, data, false, true, err.Error())
		return
	}

	http.Redirect(w, r, "/events/view/"+strconv.FormatInt(eventID, 10), http.StatusSeeOther)
}

func (h *handler) DeleteEventFromProfile(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	currentUser, err := h.currentUser(r)
	if err != nil {
		http.Redirect(w, r, loginURL, http.StatusSeeOther)
		return
	}

	id, err := strconv.ParseInt(ps.ByName("id"), 10, 64)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}

	item, err := h.eventService.GetEventByID(r.Context(), id)
	if err != nil || item.AuthorID != currentUser.ID {
		http.NotFound(w, r)
		return
	}

	if err := h.eventService.DeleteEvent(r.Context(), id); err != nil {
		h.logger.WithError(err).Error("delete event failed")
		http.Redirect(w, r, profileURL, http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, profileURL, http.StatusSeeOther)
}

func (h *handler) loadEventPageData(r *http.Request, eventID, userID int64) (*eventPageData, error) {
	item, err := h.eventService.GetEventByID(r.Context(), eventID)
	if err != nil {
		return nil, err
	}
	if item.AuthorID != userID {
		return nil, common.ErrNotFound
	}

	eventVenue, err := h.venueService.GetEventVenueByEventID(r.Context(), eventID)
	if err != nil && !errors.Is(err, common.ErrNotFound) {
		return nil, err
	}
	if errors.Is(err, common.ErrNotFound) {
		eventVenue = nil
	}

	eventMenuItems, err := h.eventService.ListEventMenuItems(r.Context(), eventID)
	if err != nil {
		return nil, err
	}

	eventEquipment := []*equipmentdomain.EventVenueEquipment{}
	if eventVenue != nil {
		eventEquipment, err = h.equipmentService.ListEventVenueEquipment(r.Context(), eventVenue.ID)
		if err != nil {
			return nil, err
		}
	}
	eventIngredientActuals, err := h.eventService.ListEventItemIngredientsByEvent(r.Context(), eventID)
	if err != nil {
		return nil, err
	}
	eventMenuItemIDByMenuItemID := make(map[int64]int64, len(eventMenuItems))
	for _, item := range eventMenuItems {
		if item != nil {
			eventMenuItemIDByMenuItemID[item.MenuItemID] = item.ID
		}
	}
	eventIngredientActualByKey := make(map[string]*eventdomain.EventItemIngredient, len(eventIngredientActuals))
	for _, item := range eventIngredientActuals {
		if item == nil {
			continue
		}
		menuItemID := int64(0)
		for candidateMenuItemID, eventMenuItemID := range eventMenuItemIDByMenuItemID {
			if eventMenuItemID == item.EventMenuItemID {
				menuItemID = candidateMenuItemID
				break
			}
		}
		if menuItemID > 0 {
			eventIngredientActualByKey[eventIngredientActualKey(menuItemID, item.IngredientID)] = item
		}
	}

	venues, err := h.venueService.ListVenues(r.Context(), 500, 0)
	if err != nil {
		return nil, err
	}

	menuItems, err := h.menuService.ListMenuItems(r.Context(), 500, 0)
	if err != nil {
		return nil, err
	}

	categories, err := h.menuService.ListMenuCategories(r.Context(), 100, 0)
	if err != nil {
		return nil, err
	}

	selectedMenu := make(map[int64]bool, len(eventMenuItems))
	for _, item := range eventMenuItems {
		if item != nil {
			selectedMenu[item.MenuItemID] = true
		}
	}

	selectedVenueID := int64(0)
	if eventVenue != nil {
		selectedVenueID = eventVenue.VenueID
	}

	return &eventPageData{
		item:                   item,
		eventVenue:             eventVenue,
		eventMenuItems:         eventMenuItems,
		eventEquipment:         eventEquipment,
		eventIngredientActuals: eventIngredientActualByKey,
		venues:                 venues,
		menuItems:              menuItems,
		categories:             categories,
		selectedMenu:           selectedMenu,
		selectedVenueID:        selectedVenueID,
	}, nil
}

func (h *handler) renderEventPage(w http.ResponseWriter, r *http.Request, data *eventPageData, isEdit bool, isActualCosts bool, errorMessage string) {
	var calculation *functionmodule.CalculationResult
	if h.calculationInput != nil {
		result, err := h.calculationInput.CalculateEvent(r.Context(), data.item.ID, functionmodule.BuildEventInputOptions{})
		if err != nil {
			h.logger.WithError(err).Warn("event page calculation failed")
		} else {
			calculation = &result
		}
	}

	h.render(w, http.StatusOK, "event_show.gohtml", TemplateData{
		Title:                  data.item.Name,
		Page:                   "events",
		IsAuthorized:           true,
		Error:                  errorMessage,
		Event:                  data.item,
		EventVenue:             data.eventVenue,
		EventMenu:              data.eventMenuItems,
		EventEquipment:         data.eventEquipment,
		EventIngredientActuals: data.eventIngredientActuals,
		EventEdit:              isEdit,
		EventActualCosts:       isActualCosts,
		Venues:                 data.venues,
		MenuItems:              buildMenuItemViews(r.Context(), data.menuItems, data.categories, nil, h.menuService),
		Categories:             data.categories,
		SelectedVenue:          data.selectedVenueID,
		SelectedMenu:           data.selectedMenu,
		Calculation:            calculation,
	})
}

type eventFormRequest struct {
	createEventRequest
	rentDate time.Time
}

func (h *handler) eventRequestFromForm(r *http.Request) (*eventFormRequest, error) {
	rentDate, err := parseEventDate(r.FormValue("rent_date"))
	if err != nil {
		return nil, errors.New("Укажи дату аренды.")
	}

	rentHours, err := strconv.ParseFloat(strings.TrimSpace(r.FormValue("rent_hours")), 64)
	if err != nil || rentHours <= 0 {
		return nil, errors.New("Время аренды должно быть больше 0.")
	}

	pricePerHour, err := strconv.ParseFloat(strings.TrimSpace(r.FormValue("price_per_hour")), 64)
	if err != nil || pricePerHour < 0 {
		return nil, errors.New("Стоимость часа не может быть отрицательной.")
	}

	deposit, err := strconv.ParseFloat(strings.TrimSpace(r.FormValue("deposit")), 64)
	if err != nil || deposit < 0 {
		return nil, errors.New("Залог не может быть отрицательным.")
	}

	population, err := strconv.Atoi(strings.TrimSpace(r.FormValue("population")))
	if err != nil || population < 0 {
		return nil, errors.New("Расчетное число посетителей не может быть отрицательным.")
	}

	teamCount, err := strconv.Atoi(strings.TrimSpace(r.FormValue("team_members_count")))
	if err != nil || teamCount < 0 {
		return nil, errors.New("Число членов команды не может быть отрицательным.")
	}

	pricingMinGuests := 0
	rawPricingMinGuests := strings.TrimSpace(r.FormValue("pricing_min_guests"))
	if rawPricingMinGuests != "" {
		pricingMinGuests, err = strconv.Atoi(rawPricingMinGuests)
		if err != nil || pricingMinGuests < 0 {
			return nil, errors.New("Минимальное число гостей не может быть отрицательным.")
		}
	}

	venueID, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("venue_id")), 10, 64)
	if err != nil || venueID <= 0 {
		return nil, errors.New("Выбери площадку.")
	}

	menuIDs := make([]int64, 0, len(r.Form["menu_item_ids"]))
	for _, raw := range r.Form["menu_item_ids"] {
		id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err != nil || id <= 0 {
			return nil, errors.New("Позиция меню указана некорректно.")
		}
		menuIDs = append(menuIDs, id)
	}
	if len(menuIDs) == 0 {
		return nil, errors.New("Выбери хотя бы одну позицию меню.")
	}

	req := &eventFormRequest{
		createEventRequest: createEventRequest{
			Name:             strings.TrimSpace(r.FormValue("name")),
			VenueID:          venueID,
			RentDate:         rentDate.Format(eventDateDisplayLayout),
			RentHours:        rentHours,
			PricePerHour:     pricePerHour,
			Deposit:          deposit,
			Population:       population,
			TeamCount:        teamCount,
			PricingMinGuests: pricingMinGuests,
			MenuItemIDs:      menuIDs,
		},
		rentDate: rentDate,
	}
	req.MenuQuantities = menuQuantitiesFromForm(r)
	req.MenuActuals = menuActualsFromForm(r)
	req.IngredientActuals = ingredientActualsFromForm(r)
	req.CategoryPlans = categoryPlansFromForm(r)
	req.Equipment = eventEquipmentFromForm(r)

	return req, nil
}

func ingredientActualsFromForm(r *http.Request) []eventIngredientActualRequest {
	menuIDs := r.Form["actual_ingredient_menu_item_id"]
	ingredientIDs := r.Form["actual_ingredient_id"]
	if len(menuIDs) == 0 || len(ingredientIDs) == 0 {
		return nil
	}

	count := len(menuIDs)
	if len(ingredientIDs) < count {
		count = len(ingredientIDs)
	}

	out := make([]eventIngredientActualRequest, 0, count)
	for i := 0; i < count; i++ {
		menuItemID, err := strconv.ParseInt(strings.TrimSpace(menuIDs[i]), 10, 64)
		if err != nil || menuItemID <= 0 {
			continue
		}
		ingredientID, err := strconv.ParseInt(strings.TrimSpace(ingredientIDs[i]), 10, 64)
		if err != nil || ingredientID <= 0 {
			continue
		}

		key := strconv.FormatInt(menuItemID, 10) + "_" + strconv.FormatInt(ingredientID, 10)
		price := 0.0
		rawPrice := strings.TrimSpace(r.FormValue("actual_ingredient_unit_price_" + key))
		if rawPrice != "" {
			price, _ = strconv.ParseFloat(rawPrice, 64)
		}

		out = append(out, eventIngredientActualRequest{
			MenuItemID:      menuItemID,
			IngredientID:    ingredientID,
			ActualUnitPrice: price,
			Description:     strings.TrimSpace(r.FormValue("actual_ingredient_description_" + key)),
		})
	}

	return out
}

func menuActualsFromForm(r *http.Request) []eventMenuActualRequest {
	ids := r.Form["actual_menu_item_id"]
	if len(ids) == 0 {
		return nil
	}

	out := make([]eventMenuActualRequest, 0, len(ids))
	for _, rawID := range ids {
		id, err := strconv.ParseInt(strings.TrimSpace(rawID), 10, 64)
		if err != nil || id <= 0 {
			continue
		}

		price := 0.0
		rawPrice := strings.TrimSpace(r.FormValue("actual_unit_price_" + strconv.FormatInt(id, 10)))
		if rawPrice != "" {
			price, _ = strconv.ParseFloat(rawPrice, 64)
		}

		out = append(out, eventMenuActualRequest{
			MenuItemID:      id,
			ActualUnitPrice: price,
			Description:     strings.TrimSpace(r.FormValue("actual_description_" + strconv.FormatInt(id, 10))),
		})
	}

	return out
}

func eventEquipmentFromForm(r *http.Request) []eventEquipmentRequest {
	ids := r.Form["equipment_venue_equipment_id"]
	if len(ids) == 0 {
		return nil
	}

	out := make([]eventEquipmentRequest, 0, len(ids))
	for _, rawID := range ids {
		id, err := strconv.ParseInt(strings.TrimSpace(rawID), 10, 64)
		if err != nil || id <= 0 {
			continue
		}
		quantity, err := strconv.Atoi(strings.TrimSpace(r.FormValue("equipment_quantity_" + strconv.FormatInt(id, 10))))
		if err != nil || quantity <= 0 {
			continue
		}
		out = append(out, eventEquipmentRequest{
			VenueEquipmentID: id,
			Quantity:         quantity,
		})
	}

	return out
}

func (h *handler) syncEventMenuItems(r *http.Request, eventID int64, existing []*eventdomain.EventMenuItem, selectedMenuIDs []int64) error {
	selected := make(map[int64]struct{}, len(selectedMenuIDs))
	for _, id := range selectedMenuIDs {
		selected[id] = struct{}{}
	}

	existingByMenuID := make(map[int64]*eventdomain.EventMenuItem, len(existing))
	for _, item := range existing {
		if item == nil {
			continue
		}
		existingByMenuID[item.MenuItemID] = item
		if _, ok := selected[item.MenuItemID]; !ok {
			if err := h.eventService.DeleteEventMenuItem(r.Context(), item.ID); err != nil {
				return err
			}
		}
	}

	for menuItemID := range selected {
		if _, ok := existingByMenuID[menuItemID]; ok {
			continue
		}

		menuItem, err := h.menuService.GetMenuItemByID(r.Context(), menuItemID)
		if err != nil {
			return err
		}

		link := &eventdomain.EventMenuItem{
			EventID:          eventID,
			MenuItemID:       menuItem.ID,
			PlannedQuantity:  0,
			ActualQuantity:   0,
			PlannedUnitPrice: menuItem.CurrentPrice,
			ActualUnitPrice:  0,
			ActualTotalPrice: 0,
		}

		if err := h.eventService.CreateEventMenuItem(r.Context(), link); err != nil {
			return err
		}
	}

	return nil
}

func menuQuantitiesFromForm(r *http.Request) []eventMenuQuantityRequest {
	ids := r.Form["menu_quantity_id"]
	values := r.Form["menu_quantity_value"]
	if len(ids) == 0 || len(values) == 0 {
		return nil
	}

	count := len(ids)
	if len(values) < count {
		count = len(values)
	}

	out := make([]eventMenuQuantityRequest, 0, count)
	for i := 0; i < count; i++ {
		id, err := strconv.ParseInt(strings.TrimSpace(ids[i]), 10, 64)
		if err != nil || id <= 0 {
			continue
		}

		quantity, err := strconv.ParseFloat(strings.TrimSpace(values[i]), 64)
		if err != nil || quantity < 0 {
			continue
		}

		out = append(out, eventMenuQuantityRequest{
			MenuItemID: id,
			Quantity:   quantity,
		})
	}

	return out
}

func categoryPlansFromForm(r *http.Request) []functionmodule.CategoryPlanInput {
	names := r.Form["category_plan_name"]
	strategies := r.Form["category_plan_strategy"]
	totals := r.Form["category_plan_total_quantity"]
	if len(names) == 0 || len(strategies) == 0 {
		return nil
	}

	count := len(names)
	if len(strategies) < count {
		count = len(strategies)
	}

	out := make([]functionmodule.CategoryPlanInput, 0, count)
	for i := 0; i < count; i++ {
		name := strings.TrimSpace(names[i])
		strategy := functionmodule.DistributionStrategy(strings.TrimSpace(strategies[i]))
		if name == "" || strategy == "" {
			continue
		}

		total := 0.0
		if i < len(totals) {
			total, _ = strconv.ParseFloat(strings.TrimSpace(totals[i]), 64)
		}

		out = append(out, functionmodule.CategoryPlanInput{
			CategoryName:  name,
			Strategy:      strategy,
			TotalQuantity: total,
			Rounding:      functionmodule.RoundingBalanced,
		})
	}

	return out
}

func (h *handler) calculationInputFromPreviewRequest(r *http.Request, req calculateEventRequest) (functionmodule.CalculationInput, error) {
	if req.Population <= 0 {
		return functionmodule.CalculationInput{}, functionmodule.ErrPopulationRequired
	}
	if req.TeamCount < 0 {
		return functionmodule.CalculationInput{}, functionmodule.ErrTeamCountInvalid
	}
	if req.PricingMinGuests < 0 {
		return functionmodule.CalculationInput{}, common.ErrInvalidArgument
	}
	if req.VenueID <= 0 {
		return functionmodule.CalculationInput{}, common.ErrVenueIDInvalid
	}
	if req.RentHours < 0 || req.PricePerHour < 0 || req.Deposit < 0 {
		return functionmodule.CalculationInput{}, common.ErrInvalidArgument
	}
	if len(req.MenuItemIDs) == 0 {
		return functionmodule.CalculationInput{}, common.ErrMenuItemIDInvalid
	}

	menuItems, err := h.previewMenuInputs(r, req.MenuItemIDs, req.MenuQuantities, req.MenuActuals, req.IngredientActuals)
	if err != nil {
		return functionmodule.CalculationInput{}, err
	}

	equipment, err := h.previewEquipmentInputs(r, req.EventID, req.VenueID, req.Equipment)
	if err != nil {
		return functionmodule.CalculationInput{}, err
	}

	return functionmodule.CalculationInput{
		Population:       req.Population,
		TeamMembersCount: req.TeamCount,
		PricingMinGuests: req.PricingMinGuests,
		MenuItems:        menuItems,
		CategoryPlans:    req.CategoryPlans,
		Venue: functionmodule.VenueInput{
			PricePerHour: req.PricePerHour,
			RentHours:    req.RentHours,
			Deposit:      req.Deposit,
			Equipment:    equipment,
		},
		AdditionalCosts: req.AdditionalCosts,
	}, nil
}

func (h *handler) previewMenuInputs(r *http.Request, menuItemIDs []int64, quantities []eventMenuQuantityRequest, actuals []eventMenuActualRequest, ingredientActuals []eventIngredientActualRequest) ([]functionmodule.MenuItemInput, error) {
	seen := make(map[int64]struct{}, len(menuItemIDs))
	out := make([]functionmodule.MenuItemInput, 0, len(menuItemIDs))
	manualQuantities := make(map[int64]float64, len(quantities))
	for _, item := range quantities {
		if item.MenuItemID > 0 && item.Quantity >= 0 {
			manualQuantities[item.MenuItemID] = item.Quantity
		}
	}
	actualUnitPrices := make(map[int64]float64, len(actuals))
	for _, item := range actuals {
		if item.MenuItemID > 0 && item.ActualUnitPrice > 0 {
			actualUnitPrices[item.MenuItemID] = item.ActualUnitPrice
		}
	}
	ingredientActualPrices := make(map[string]float64, len(ingredientActuals))
	for _, item := range ingredientActuals {
		if item.MenuItemID > 0 && item.IngredientID > 0 && item.ActualUnitPrice > 0 {
			ingredientActualPrices[eventIngredientActualKey(item.MenuItemID, item.IngredientID)] = item.ActualUnitPrice
		}
	}

	for _, id := range menuItemIDs {
		if id <= 0 {
			return nil, common.ErrMenuItemIDInvalid
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}

		menuItem, err := h.menuService.GetMenuItemByID(r.Context(), id)
		if err != nil {
			return nil, err
		}

		category, err := h.menuService.GetMenuCategoryByID(r.Context(), menuItem.CategoryID)
		if err != nil {
			return nil, err
		}

		input := functionmodule.MenuItemInput{
			ID:              menuItem.ID,
			Name:            menuItem.Name,
			CategoryName:    category.Name,
			ItemType:        menuItem.ItemType,
			Unit:            menuItem.Unit,
			UnitPrice:       menuItem.CurrentPrice,
			LoveCoefficient: functionmodule.DefaultLoveCoefficient(category.Name, menuItem.Name),
		}
		if quantity, ok := manualQuantities[menuItem.ID]; ok {
			input.ManualQuantity = &quantity
		}
		if actualUnitPrice, ok := actualUnitPrices[menuItem.ID]; ok {
			input.ActualUnitPrice = &actualUnitPrice
		}

		if menuItem.ItemType == "recipe" {
			ingredients, err := h.previewRecipeIngredients(r, menuItem.ID, ingredientActualPrices)
			if err != nil {
				return nil, err
			}
			input.Ingredients = ingredients
		}

		out = append(out, input)
	}

	return out, nil
}

func (h *handler) previewRecipeIngredients(r *http.Request, menuItemID int64, actualPrices map[string]float64) ([]functionmodule.RecipeIngredientInput, error) {
	links, err := h.menuService.ListMenuItemIngredients(r.Context(), menuItemID)
	if err != nil {
		return nil, err
	}

	out := make([]functionmodule.RecipeIngredientInput, 0, len(links))
	for _, link := range links {
		if link == nil {
			continue
		}

		ingredient, err := h.menuService.GetIngredientByID(r.Context(), link.IngredientID)
		if err != nil {
			return nil, err
		}

		input := functionmodule.RecipeIngredientInput{
			ID:              ingredient.ID,
			Name:            ingredient.Name,
			Unit:            ingredient.Unit,
			QuantityPerItem: link.Quantity,
			PackageQuantity: ingredient.PackageQuantity,
			PackagePrice:    ingredient.PackagePrice,
		}
		if price, ok := actualPrices[eventIngredientActualKey(menuItemID, ingredient.ID)]; ok && price > 0 {
			input.ActualPackagePrice = &price
		}
		out = append(out, input)
	}

	return out, nil
}

func (h *handler) previewEquipmentInputs(r *http.Request, eventID int64, venueID int64, inputs []eventEquipmentRequest) ([]functionmodule.EquipmentInput, error) {
	if len(inputs) == 0 && eventID > 0 {
		eventVenue, err := h.venueService.GetEventVenueByEventID(r.Context(), eventID)
		if err != nil && !errors.Is(err, common.ErrNotFound) {
			return nil, err
		}
		if eventVenue != nil {
			items, err := h.equipmentService.ListEventVenueEquipment(r.Context(), eventVenue.ID)
			if err != nil {
				return nil, err
			}
			out := make([]functionmodule.EquipmentInput, 0, len(items))
			for _, item := range items {
				if item == nil {
					continue
				}
				name := ""
				equipment, err := h.equipmentService.GetEquipmentByID(r.Context(), item.EquipmentID)
				if err != nil && !errors.Is(err, common.ErrNotFound) {
					return nil, err
				}
				if equipment != nil {
					name = equipment.Name
				}
				out = append(out, functionmodule.EquipmentInput{
					ID:       item.EquipmentID,
					Name:     name,
					Quantity: item.Quantity,
					Price:    item.PriceSnapshot,
				})
			}
			return out, nil
		}
	}

	if len(inputs) == 0 {
		return nil, nil
	}

	venueEquipment, err := h.equipmentService.ListVenueEquipment(r.Context(), venueID)
	if err != nil {
		return nil, err
	}

	byID := make(map[int64]*equipmentdomain.VenueEquipment, len(venueEquipment))
	for _, item := range venueEquipment {
		if item != nil {
			byID[item.ID] = item
		}
	}

	out := make([]functionmodule.EquipmentInput, 0, len(inputs))
	seen := make(map[int64]struct{}, len(inputs))
	for _, input := range inputs {
		if input.VenueEquipmentID <= 0 || input.Quantity <= 0 {
			return nil, common.ErrInvalidArgument
		}
		if _, ok := seen[input.VenueEquipmentID]; ok {
			continue
		}
		seen[input.VenueEquipmentID] = struct{}{}

		venueEquipmentItem := byID[input.VenueEquipmentID]
		if venueEquipmentItem == nil || !venueEquipmentItem.IsAvailable {
			return nil, common.ErrVenueEquipmentIDInvalid
		}

		name := ""
		equipment, err := h.equipmentService.GetEquipmentByID(r.Context(), venueEquipmentItem.EquipmentID)
		if err != nil && !errors.Is(err, common.ErrNotFound) {
			return nil, err
		}
		if equipment != nil {
			name = equipment.Name
		}

		priceSnapshot := 0.0
		price, err := h.equipmentService.GetCurrentVenueEquipmentPrice(r.Context(), venueEquipmentItem.ID)
		if err != nil && !errors.Is(err, common.ErrNotFound) {
			return nil, err
		}
		if price != nil {
			priceSnapshot = price.Price
		}

		out = append(out, functionmodule.EquipmentInput{
			ID:       venueEquipmentItem.EquipmentID,
			Name:     name,
			Quantity: input.Quantity,
			Price:    priceSnapshot,
		})
	}

	return out, nil
}

func (h *handler) updateEventMenuCalculationSnapshots(ctx context.Context, eventID int64) error {
	if h.calculationInput == nil {
		return nil
	}

	result, err := h.calculationInput.CalculateEvent(ctx, eventID, functionmodule.BuildEventInputOptions{})
	if err != nil {
		return err
	}

	return h.updateEventMenuSnapshotsFromResult(ctx, eventID, result)
}

func (h *handler) updateEventMenuSnapshotsFromResult(ctx context.Context, eventID int64, result functionmodule.CalculationResult) error {
	byMenuItemID := make(map[int64]functionmodule.MenuItemCalculationResult, len(result.Menu.Items))
	for _, item := range result.Menu.Items {
		byMenuItemID[item.ID] = item
	}

	eventMenuItems, err := h.eventService.ListEventMenuItems(ctx, eventID)
	if err != nil {
		return err
	}

	for _, item := range eventMenuItems {
		if item == nil {
			continue
		}

		calculated, ok := byMenuItemID[item.MenuItemID]
		if !ok {
			continue
		}

		item.PlannedQuantity = calculated.Quantity
		item.PlannedUnitPrice = calculated.UnitPrice
		if calculated.HasActualCost {
			item.ActualUnitPrice = calculated.ActualUnitPrice
			item.ActualTotalPrice = calculated.ActualTotalPrice
		} else if item.ActualUnitPrice > 0 {
			item.ActualTotalPrice = item.PlannedQuantity * item.ActualUnitPrice
		}
		if err := h.eventService.UpdateEventMenuItem(ctx, item); err != nil {
			return err
		}
	}

	return h.updateEventIngredientSnapshotsFromResult(ctx, eventID, result)
}

func (h *handler) updateEventIngredientSnapshotsFromResult(ctx context.Context, eventID int64, result functionmodule.CalculationResult) error {
	if len(result.Menu.Ingredients) == 0 {
		return nil
	}

	eventMenuItems, err := h.eventService.ListEventMenuItems(ctx, eventID)
	if err != nil {
		return err
	}
	eventMenuItemByMenuItemID := make(map[int64]*eventdomain.EventMenuItem, len(eventMenuItems))
	for _, item := range eventMenuItems {
		if item != nil {
			eventMenuItemByMenuItemID[item.MenuItemID] = item
		}
	}

	for _, ingredient := range result.Menu.Ingredients {
		eventMenuItem := eventMenuItemByMenuItemID[ingredient.MenuItemID]
		if eventMenuItem == nil {
			continue
		}
		item := &eventdomain.EventItemIngredient{
			EventMenuItemID:  eventMenuItem.ID,
			IngredientID:     ingredient.IngredientID,
			PlannedQuantity:  ingredient.PackagesNeeded,
			PlannedUnitPrice: ingredient.PackagePrice,
			PlannedTotal:     ingredient.TotalPrice,
			ActualQuantity:   ingredient.PackagesNeeded,
			ActualUnitPrice:  ingredient.ActualPackagePrice,
			ActualTotal:      ingredient.ActualTotalPrice,
		}
		if err := h.eventService.UpsertEventItemIngredient(ctx, item); err != nil {
			return err
		}
	}

	return nil
}

func (h *handler) applyEventMenuActuals(ctx context.Context, eventID int64, actuals []eventMenuActualRequest) error {
	if len(actuals) == 0 {
		return nil
	}

	eventMenuItems, err := h.eventService.ListEventMenuItems(ctx, eventID)
	if err != nil {
		return err
	}

	byMenuItemID := make(map[int64]*eventdomain.EventMenuItem, len(eventMenuItems))
	for _, item := range eventMenuItems {
		if item != nil {
			byMenuItemID[item.MenuItemID] = item
		}
	}

	for _, actual := range actuals {
		item := byMenuItemID[actual.MenuItemID]
		if item == nil {
			continue
		}
		if actual.ActualUnitPrice < 0 {
			return common.ErrPriceNegative
		}

		item.ActualUnitPrice = actual.ActualUnitPrice
		item.ActualTotalPrice = item.PlannedQuantity * actual.ActualUnitPrice
		description := strings.TrimSpace(actual.Description)
		if description == "" {
			item.Notes = nil
		} else {
			item.Notes = &description
		}

		if err := h.eventService.UpdateEventMenuItem(ctx, item); err != nil {
			return err
		}
	}

	return nil
}

func (h *handler) applyEventIngredientActuals(ctx context.Context, eventID int64, actuals []eventIngredientActualRequest) error {
	if len(actuals) == 0 {
		return nil
	}

	eventMenuItems, err := h.eventService.ListEventMenuItems(ctx, eventID)
	if err != nil {
		return err
	}
	eventMenuItemByMenuItemID := make(map[int64]*eventdomain.EventMenuItem, len(eventMenuItems))
	for _, item := range eventMenuItems {
		if item != nil {
			eventMenuItemByMenuItemID[item.MenuItemID] = item
		}
	}

	existing, err := h.eventService.ListEventItemIngredientsByEvent(ctx, eventID)
	if err != nil {
		return err
	}
	existingByKey := make(map[string]*eventdomain.EventItemIngredient, len(existing))
	for _, item := range existing {
		if item == nil {
			continue
		}
		menuItemID := int64(0)
		for candidateMenuItemID, eventMenuItem := range eventMenuItemByMenuItemID {
			if eventMenuItem.ID == item.EventMenuItemID {
				menuItemID = candidateMenuItemID
				break
			}
		}
		if menuItemID > 0 {
			existingByKey[eventIngredientActualKey(menuItemID, item.IngredientID)] = item
		}
	}

	for _, actual := range actuals {
		eventMenuItem := eventMenuItemByMenuItemID[actual.MenuItemID]
		if eventMenuItem == nil {
			continue
		}
		if actual.ActualUnitPrice < 0 {
			return common.ErrPriceNegative
		}

		item := existingByKey[eventIngredientActualKey(actual.MenuItemID, actual.IngredientID)]
		if item == nil {
			item = &eventdomain.EventItemIngredient{
				EventMenuItemID: eventMenuItem.ID,
				IngredientID:    actual.IngredientID,
			}
		}
		item.ActualQuantity = item.PlannedQuantity
		item.ActualUnitPrice = actual.ActualUnitPrice
		item.ActualTotal = item.ActualQuantity * item.ActualUnitPrice
		description := strings.TrimSpace(actual.Description)
		if description == "" {
			item.Notes = nil
		} else {
			item.Notes = &description
		}

		if err := h.eventService.UpsertEventItemIngredient(ctx, item); err != nil {
			return err
		}
	}

	return nil
}

func calculationResponse(result functionmodule.CalculationResult) map[string]any {
	actual := map[string]any{
		"available": false,
	}
	if result.Costs.HasActualMenu {
		minimumRevenue := result.Ticket.RecommendedTicket * float64(result.Ticket.MinimumGuests)
		plannedRevenue := result.Ticket.RecommendedTicket * float64(result.Ticket.PaidGuests)
		organizers := result.Ticket.OrganizersCount
		if organizers < 1 {
			organizers = 1
		}
		profitMinWithDepositReturn := minimumRevenue - result.Costs.ActualTotalWithoutDeposit
		profitMinWithoutDepositReturn := minimumRevenue - result.Costs.ActualTotalWithDeposit
		profitPlannedWithDepositReturn := plannedRevenue - result.Costs.ActualTotalWithoutDeposit
		profitPlannedWithoutDepositReturn := plannedRevenue - result.Costs.ActualTotalWithDeposit
		paidGuests := result.Ticket.PaidGuests
		if paidGuests < 1 {
			paidGuests = 1
		}
		actual = map[string]any{
			"available":                                              true,
			"actual_total_without_deposit":                           result.Costs.ActualTotalWithoutDeposit,
			"actual_total_with_deposit":                              result.Costs.ActualTotalWithDeposit,
			"profit_at_minimum_with_deposit_return":                  profitMinWithDepositReturn,
			"profit_at_minimum_without_deposit_return":               profitMinWithoutDepositReturn,
			"profit_at_planned_with_deposit_return":                  profitPlannedWithDepositReturn,
			"profit_at_planned_without_deposit_return":               profitPlannedWithoutDepositReturn,
			"profit_per_organizer_at_minimum_with_deposit_return":    profitMinWithDepositReturn / float64(organizers),
			"profit_per_organizer_at_minimum_without_deposit_return": profitMinWithoutDepositReturn / float64(organizers),
			"profit_per_organizer_at_planned_with_deposit_return":    profitPlannedWithDepositReturn / float64(organizers),
			"profit_per_organizer_at_planned_without_deposit_return": profitPlannedWithoutDepositReturn / float64(organizers),
			"profit_per_guest_at_planned_with_deposit_return":        profitPlannedWithDepositReturn / float64(paidGuests),
			"profit_per_guest_at_planned_without_deposit_return":     profitPlannedWithoutDepositReturn / float64(paidGuests),
		}
	}

	return map[string]any{
		"population":         result.Population,
		"team_members_count": result.TeamMembersCount,
		"pricing_min_guests": result.PricingMinGuests,
		"paid_guests":        result.PaidGuests,
		"costs": map[string]any{
			"venue_rent":                   result.Costs.VenueRent,
			"deposit":                      result.Costs.Deposit,
			"equipment":                    result.Costs.Equipment,
			"menu":                         result.Costs.Menu,
			"actual_menu":                  result.Costs.ActualMenu,
			"has_actual_menu":              result.Costs.HasActualMenu,
			"additional":                   result.Costs.Additional,
			"total_without_deposit":        result.Costs.TotalWithoutDeposit,
			"total_with_deposit":           result.Costs.TotalWithDeposit,
			"cash_required":                result.Costs.CashRequired,
			"actual_total_without_deposit": result.Costs.ActualTotalWithoutDeposit,
			"actual_total_with_deposit":    result.Costs.ActualTotalWithDeposit,
		},
		"ticket": map[string]any{
			"paid_guests":                                            result.Ticket.PaidGuests,
			"minimum_guests":                                         result.Ticket.MinimumGuests,
			"organizers_count":                                       result.Ticket.OrganizersCount,
			"break_even_ticket":                                      result.Ticket.BreakEvenTicket,
			"break_even_ticket_without_deposit":                      result.Ticket.WithoutDepositPerGuest,
			"cash_required_per_guest":                                result.Ticket.CashRequiredPerGuest,
			"cost_per_planned_guest":                                 result.Ticket.CostPerPlannedGuest,
			"cost_per_minimum_guest":                                 result.Ticket.CostPerMinimumGuest,
			"minimum_safe_ticket":                                    result.Ticket.MinimumSafeTicket,
			"recommended_ticket":                                     result.Ticket.RecommendedTicket,
			"expected_revenue_at_minimum":                            result.Ticket.ExpectedRevenueAtMinimum,
			"expected_profit_at_minimum":                             result.Ticket.ExpectedProfitAtMinimum,
			"expected_revenue_at_planned":                            result.Ticket.ExpectedRevenueAtPlanned,
			"profit_at_minimum_with_deposit_return":                  result.Ticket.ProfitAtMinimumWithDepositReturn,
			"profit_at_minimum_without_deposit_return":               result.Ticket.ProfitAtMinimumWithoutDepositReturn,
			"profit_at_planned_with_deposit_return":                  result.Ticket.ProfitAtPlannedWithDepositReturn,
			"profit_at_planned_without_deposit_return":               result.Ticket.ProfitAtPlannedWithoutDepositReturn,
			"profit_per_organizer_at_minimum_with_deposit_return":    result.Ticket.ProfitPerOrganizerAtMinimumWithDepositReturn,
			"profit_per_organizer_at_minimum_without_deposit_return": result.Ticket.ProfitPerOrganizerAtMinimumWithoutDepositReturn,
			"profit_per_organizer_at_planned_with_deposit_return":    result.Ticket.ProfitPerOrganizerAtPlannedWithDepositReturn,
			"profit_per_organizer_at_planned_without_deposit_return": result.Ticket.ProfitPerOrganizerAtPlannedWithoutDepositReturn,
			"risk_at_minimum_with_deposit_return":                    result.Ticket.RiskAtMinimumWithDepositReturn,
			"risk_at_minimum_without_deposit_return":                 result.Ticket.RiskAtMinimumWithoutDepositReturn,
			"risk_per_organizer_at_minimum_with_deposit_return":      result.Ticket.RiskPerOrganizerAtMinimumWithDepositReturn,
			"risk_per_organizer_at_minimum_without_deposit_return":   result.Ticket.RiskPerOrganizerAtMinimumWithoutDepositReturn,
			"risk_over_limit":                                        result.Ticket.RiskOverLimit,
			"max_allowed_loss":                                       result.Ticket.MaxAllowedLoss,
			"max_allowed_loss_per_organizer":                         result.Ticket.MaxAllowedLossPerOrganizer,
			"psychological_ceiling":                                  result.Ticket.PsychologicalCeiling,
			"requires_price_above_ceiling":                           result.Ticket.RequiresPriceAboveCeiling,
			"warning":                                                result.Ticket.Warning,
		},
		"menu": map[string]any{
			"total_cost":               result.Menu.TotalCost,
			"actual_total_cost":        result.Menu.ActualTotalCost,
			"has_complete_actual_cost": result.Menu.HasCompleteActualCost,
			"categories":               result.Menu.Categories,
			"items":                    result.Menu.Items,
			"ingredients":              result.Menu.Ingredients,
		},
		"venue":  result.Venue,
		"actual": actual,
	}
}

func writeWebJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
