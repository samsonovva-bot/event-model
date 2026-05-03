package menu

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"myapp/internal/users"
	"myapp/pkg/logger"

	"github.com/julienschmidt/httprouter"
)

const authCookieName = "auth_email"

type Handler struct {
	service     *Service
	userService users.Service
	log         *logger.Logger
}

type createCategoryRequest struct {
	Name string `json:"name"`
}

type bulkDeleteIngredientsRequest struct {
    IDs []int64 `json:"ids"`
}

type createIngredientRequest struct {
	IngredientID    *int64   `json:"ingredient_id"`
	IngredientName  *string  `json:"ingredient_name"`
	IngredientUnit  *string  `json:"ingredient_unit"`
	PackageQuantity *float64 `json:"package_quantity"`
	PackagePrice    *float64 `json:"package_price"`
	ProductURL      string   `json:"product_url"`
	Quantity        float64  `json:"quantity"`
}

type createMenuItemRequest struct {
	Name         string                    `json:"name"`
	CategoryID   int64                     `json:"category_id"`
	ItemType     string                    `json:"item_type"`
	RecipeText   *string                   `json:"recipe_text"`
	Unit         string                    `json:"unit"`
	CurrentPrice float64                   `json:"current_price"`
	ProductURL   *string                   `json:"product_url"`
	Description  *string                   `json:"description"`
	Ingredients  []createIngredientRequest `json:"ingredients"`
	CreatedBy    int64                     `json:"created_by"`
}

type updateMenuItemRequest struct {
	Name         string                    `json:"name"`
	CategoryID   int64                     `json:"category_id"`
	ItemType     string                    `json:"item_type"`
	RecipeText   string                    `json:"recipe_text"`
	Unit         string                    `json:"unit"`
	CurrentPrice float64                   `json:"current_price"`
	ProductURL   string                    `json:"product_url"`
	Description  string                    `json:"description"`
	Ingredients  []recipeIngredientRequest `json:"ingredients"`
}

type recipeIngredientRequest struct {
	IngredientID    int64   `json:"ingredient_id"`
	IngredientName  string  `json:"ingredient_name"`
	IngredientUnit  string  `json:"ingredient_unit"`
	PackageQuantity float64 `json:"package_quantity"`
	PackagePrice    float64 `json:"package_price"`
	ProductURL      string  `json:"product_url"`
	Quantity        float64 `json:"quantity"`
}

type batchItemInput struct {
	Name         string  `json:"name"`
	CurrentPrice float64 `json:"current_price"`
	ProductURL   string  `json:"product_url"`
}

type batchCreateMenuItemsRequest struct {
	CategoryID  int64            `json:"category_id"`
	Unit        string           `json:"unit"`
	Description string           `json:"description"`
	Items       []batchItemInput `json:"items"`
}

type updateIngredientRequest struct {
    Name            string  `json:"name"`
    Unit            string  `json:"unit"`
    PackageQuantity float64 `json:"package_quantity"`
    PackagePrice    float64 `json:"package_price"`
    ProductURL      string  `json:"product_url"`
}

func NewHandler(service *Service, userService users.Service, log *logger.Logger) *Handler {
	return &Handler{
		service:     service,
		userService: userService,
		log: log.
			GetLoggerWithField("layer", "handler").
			GetLoggerWithField("domain", "events").
			GetLoggerWithField("module", "menu"),
	}
}

func (h *Handler) Register(router *httprouter.Router) {
	router.GET("/menu/categories", h.ListCategories)
	router.POST("/menu/categories", h.CreateCategory)

	router.GET("/menu/ingredients", h.ListIngredients)
	router.GET("/menu/ingredients/:id", h.GetIngredientByID)

	router.GET("/menu/items", h.ListMenuItems)
	router.GET("/menu/items/:id", h.GetMenuItemByID)

	router.POST("/menu/items", h.CreateMenuItem)
	router.POST("/menu/items/batch", h.BatchCreateMenuItems)
	router.PUT("/menu/items/:id", h.UpdateMenuItem)
	router.DELETE("/menu/items/:id", h.DeleteMenuItem)

	router.PUT("/menu/ingredients/:id", h.UpdateIngredient)
    router.DELETE("/menu/ingredients/:id", h.DeleteIngredient)

	router.POST("/menu/ingredients/bulk-delete", h.BulkDeleteIngredients)
}

func (h *Handler) requireAdmin(w http.ResponseWriter, r *http.Request) (*users.User, bool) {
	currentUser, err := h.currentUser(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"error": "unauthorized",
		})
		return nil, false
	}

	if strings.ToLower(strings.TrimSpace(string(currentUser.Role))) != "admin" {
		writeJSON(w, http.StatusForbidden, map[string]any{
			"error": "forbidden",
		})
		return nil, false
	}

	return currentUser, true
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (h *Handler) ListIngredients(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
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

	items, err := h.service.ListIngredients(r.Context(), limit, offset)
	if err != nil {
		h.log.WithError(err).Error("list ingredients failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
	})
}

func (h *Handler) GetIngredientByID(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	idRaw := ps.ByName("id")
	id, err := strconv.ParseInt(idRaw, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "invalid ingredient id",
		})
		return
	}

	item, err := h.service.GetIngredientByID(r.Context(), id)
	if err != nil {
		h.log.WithError(err).Error("get ingredient by id failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) ListMenuItems(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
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

	items, err := h.service.ListMenuItems(r.Context(), limit, offset)
	if err != nil {
		h.log.WithError(err).Error("list menu items failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
	})
}

func (h *Handler) GetMenuItemByID(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	idRaw := ps.ByName("id")
	id, err := strconv.ParseInt(idRaw, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "invalid menu item id",
		})
		return
	}

	item, err := h.service.GetMenuItemByID(r.Context(), id)
	if err != nil {
		h.log.WithError(err).Error("get menu item by id failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": err.Error(),
		})
		return
	}

	if strings.ToLower(strings.TrimSpace(item.ItemType)) == "recipe" {
		ingredients, err := h.service.ListMenuItemIngredients(r.Context(), item.ID)
		if err != nil {
			h.log.WithError(err).Error("list menu item ingredients failed")
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": err.Error(),
			})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"item":        item,
			"ingredients": ingredients,
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"item": item,
	})
}

func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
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

	items, err := h.service.ListMenuCategories(r.Context(), limit, offset)
	if err != nil {
		h.log.WithError(err).Error("list menu categories failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
	})
}

func (h *Handler) CreateMenuItem(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	currentUser, err := h.currentUser(r)
	if err != nil {
		h.log.WithError(err).Warn("unauthorized create menu item attempt")
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"error": "unauthorized",
		})
		return
	}

	var req createMenuItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "invalid json body",
		})
		return
	}

	item := &MenuItem{
		Name:         req.Name,
		CategoryID:   req.CategoryID,
		ItemType:     strings.ToLower(strings.TrimSpace(req.ItemType)),
		RecipeText:   req.RecipeText,
		Unit:         req.Unit,
		CurrentPrice: req.CurrentPrice,
		ProductURL:   req.ProductURL,
		Description:  req.Description,
		CreatedBy:    currentUser.ID,
		IsActive:     true,
	}

	if item.ItemType == "recipe" {
		item.CurrentPrice = 0
	} else {
		item.CurrentPrice = req.CurrentPrice
	}

	ingredientInputs := make([]*RecipeIngredientInput, 0, len(req.Ingredients))
	for _, ingrReq := range req.Ingredients {
		input := &RecipeIngredientInput{
			Quantity:   ingrReq.Quantity,
			ProductURL: strings.TrimSpace(ingrReq.ProductURL),
		}

		if ingrReq.IngredientID != nil {
			input.IngredientID = *ingrReq.IngredientID
		}

		if ingrReq.IngredientName != nil {
			input.IngredientName = strings.TrimSpace(*ingrReq.IngredientName)
		}

		if ingrReq.IngredientUnit != nil {
			input.IngredientUnit = strings.TrimSpace(*ingrReq.IngredientUnit)
		}

		if ingrReq.PackageQuantity != nil {
			input.PackageQuantity = *ingrReq.PackageQuantity
		}

		if ingrReq.PackagePrice != nil {
			input.PackagePrice = *ingrReq.PackagePrice
		}

		ingredientInputs = append(ingredientInputs, input)
	}

	if item.ItemType == "recipe" {
		err = h.service.CreateMenuItemWithRecipe(r.Context(), item, ingredientInputs)
	} else {
		err = h.service.CreateMenuItem(r.Context(), item)
	}

	if err != nil {
		h.log.WithError(err).Error("create menu item failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) BatchCreateMenuItems(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	currentUser, err := h.currentUser(r)
	if err != nil {
		h.log.WithError(err).Warn("unauthorized batch create attempt")
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"error": "unauthorized",
		})
		return
	}

	var req batchCreateMenuItemsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "invalid json body",
		})
		return
	}

	if req.CategoryID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "category_id is required",
		})
		return
	}

	if len(req.Items) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "at least one item is required",
		})
		return
	}

	unit := strings.TrimSpace(req.Unit)
	if unit == "" {
		unit = "pcs"
	}

	description := strings.TrimSpace(req.Description)
	var descriptionPtr *string
	if description != "" {
		descriptionPtr = &description
	}

	items := make([]*MenuItem, 0, len(req.Items))
	for _, itemInput := range req.Items {
		name := strings.TrimSpace(itemInput.Name)
		if name == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": "each item must have a name",
			})
			return
		}

		if itemInput.CurrentPrice <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": fmt.Sprintf("item '%s' must have a positive price", name),
			})
			return
		}

		productURL := strings.TrimSpace(itemInput.ProductURL)
		var productURLPtr *string
		if productURL != "" {
			productURLPtr = &productURL
		}

		item := &MenuItem{
			Name:         name,
			CategoryID:   req.CategoryID,
			ItemType:     "purchased",
			Unit:         unit,
			CurrentPrice: itemInput.CurrentPrice,
			ProductURL:   productURLPtr,
			Description:  descriptionPtr,
			CreatedBy:    currentUser.ID,
			IsActive:     true,
		}

		items = append(items, item)
	}

	createdItems, err := h.service.BatchCreateMenuItems(r.Context(), items)
	if err != nil {
		h.log.WithError(err).Error("batch create menu items failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"items": createdItems,
		"count": len(createdItems),
	})
}

func (h *Handler) UpdateMenuItem(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	currentUser, ok := h.requireAdmin(w, r)
	if !ok {
		return
	}

	idRaw := ps.ByName("id")
	id, err := strconv.ParseInt(idRaw, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "invalid menu item id",
		})
		return
	}

	var req updateMenuItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "invalid json body",
		})
		return
	}

	itemType := strings.ToLower(strings.TrimSpace(req.ItemType))
	if itemType == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "item_type is required",
		})
		return
	}

	item := &MenuItem{
		ID:           id,
		Name:         strings.TrimSpace(req.Name),
		CategoryID:   req.CategoryID,
		ItemType:     itemType,
		Unit:         strings.TrimSpace(req.Unit),
		CurrentPrice: req.CurrentPrice,
		CreatedBy:    currentUser.ID,
		IsActive:     true,
	}

	if strings.TrimSpace(req.ProductURL) != "" {
		productURL := strings.TrimSpace(req.ProductURL)
		item.ProductURL = &productURL
	}

	if strings.TrimSpace(req.Description) != "" {
		description := strings.TrimSpace(req.Description)
		item.Description = &description
	}

	if itemType == "recipe" {
		if strings.TrimSpace(req.RecipeText) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": "recipe_text is required for recipe items",
			})
			return
		}

		recipeText := strings.TrimSpace(req.RecipeText)
		item.RecipeText = &recipeText

		recipeInputs := make([]*RecipeIngredientInput, 0, len(req.Ingredients))
		for _, ingr := range req.Ingredients {
			if ingr.Quantity <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]any{
					"error": "ingredient quantity must be greater than 0",
				})
				return
			}

			input := &RecipeIngredientInput{
				IngredientID:    ingr.IngredientID,
				IngredientName:  strings.TrimSpace(ingr.IngredientName),
				IngredientUnit:  strings.TrimSpace(ingr.IngredientUnit),
				PackageQuantity: ingr.PackageQuantity,
				PackagePrice:    ingr.PackagePrice,
				ProductURL:      strings.TrimSpace(ingr.ProductURL),
				Quantity:        ingr.Quantity,
			}

			recipeInputs = append(recipeInputs, input)
		}

		if len(recipeInputs) == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": "at least one ingredient is required for recipe items",
			})
			return
		}

		if err := h.service.UpdateMenuItemWithRecipe(r.Context(), item, recipeInputs); err != nil {
			h.log.WithError(err).Error("update recipe menu item failed")
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": err.Error(),
			})
			return
		}
	} else {
		if err := h.service.UpdateMenuItem(r.Context(), item); err != nil {
			h.log.WithError(err).Error("update purchased menu item failed")
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": err.Error(),
			})
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "menu item updated",
		"id":      id,
	})
}

func (h *Handler) DeleteMenuItem(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if _, ok := h.requireAdmin(w, r); !ok {
		return
	}

	idRaw := ps.ByName("id")
	id, err := strconv.ParseInt(idRaw, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "invalid menu item id",
		})
		return
	}

	if err := h.service.DeleteMenuItem(r.Context(), id); err != nil {
		h.log.WithError(err).Error("delete menu item failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": fmt.Sprintf("menu item %d deleted", id),
	})
}

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if _, err := h.currentUser(r); err != nil {
		h.log.WithError(err).Warn("unauthorized create category attempt")
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"error": "unauthorized",
		})
		return
	}

	var req createCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "invalid json body",
		})
		return
	}

	category, err := h.service.GetOrCreateMenuCategory(r.Context(), req.Name)
	if err != nil {
		h.log.WithError(err).Error("create category failed")
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, category)
}

func (h *Handler) currentUser(r *http.Request) (*users.User, error) {
	cookie, err := r.Cookie(authCookieName)
	if err != nil {
		return nil, err
	}

	email := strings.TrimSpace(strings.ToLower(cookie.Value))
	if email == "" {
		return nil, http.ErrNoCookie
	}

	return h.userService.GetByEmail(r.Context(), email)
}

func (h *Handler) UpdateIngredient(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    currentUser, ok := h.requireAdmin(w, r)
    if !ok {
        return
    }

    idRaw := ps.ByName("id")
    id, err := strconv.ParseInt(idRaw, 10, 64)
    if err != nil || id <= 0 {
        writeJSON(w, http.StatusBadRequest, map[string]any{
            "error": "invalid ingredient id",
        })
        return
    }

    var req updateIngredientRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]any{
            "error": "invalid json body",
        })
        return
    }

    ingredient := &Ingredient{
        ID:              id,
        Name:            strings.TrimSpace(req.Name),
        Unit:            strings.TrimSpace(req.Unit),
        PackageQuantity: req.PackageQuantity,
        PackagePrice:    req.PackagePrice,
        CreatedBy:       currentUser.ID,
        IsActive:        true,
    }

    if strings.TrimSpace(req.ProductURL) != "" {
        productURL := strings.TrimSpace(req.ProductURL)
        ingredient.ProductURL = &productURL
    }

    if err := h.service.UpdateIngredient(r.Context(), ingredient); err != nil {
        h.log.WithError(err).Error("update ingredient failed")
        writeJSON(w, http.StatusBadRequest, map[string]any{
            "error": err.Error(),
        })
        return
    }

    writeJSON(w, http.StatusOK, map[string]any{
        "message": "ingredient updated",
        "id":      id,
    })
}

func (h *Handler) DeleteIngredient(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }

    idRaw := ps.ByName("id")
    id, err := strconv.ParseInt(idRaw, 10, 64)
    if err != nil || id <= 0 {
        writeJSON(w, http.StatusBadRequest, map[string]any{
            "error": "invalid ingredient id",
        })
        return
    }

    if err := h.service.DeleteIngredient(r.Context(), id); err != nil {
        h.log.WithError(err).Error("delete ingredient failed")
        writeJSON(w, http.StatusBadRequest, map[string]any{
            "error": err.Error(),
        })
        return
    }

    writeJSON(w, http.StatusOK, map[string]any{
        "message": fmt.Sprintf("ingredient %d deleted", id),
    })
}

func (h *Handler) BulkDeleteIngredients(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
    if _, ok := h.requireAdmin(w, r); !ok {
        return
    }

    var req bulkDeleteIngredientsRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]any{
            "error": "invalid json body",
        })
        return
    }

    deletedIDs, blockedIDs, err := h.service.DeleteIngredients(r.Context(), req.IDs)
    if err != nil {
        h.log.WithError(err).Error("bulk delete ingredients failed")
        writeJSON(w, http.StatusBadRequest, map[string]any{
            "error": err.Error(),
        })
        return
    }

    message := fmt.Sprintf("Удалено: %d", len(deletedIDs))
    if len(blockedIDs) > 0 {
        message += fmt.Sprintf(". Не удалено: %d (используются в меню)", len(blockedIDs))
    }

    writeJSON(w, http.StatusOK, map[string]any{
        "message":     message,
        "deleted_ids": deletedIDs,
        "blocked_ids": blockedIDs,
    })
}