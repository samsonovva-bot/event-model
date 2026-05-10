package handlers

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"fmt"
	"html/template"
	"math/big"
	authotp "myapp/internal/auth_otp"
	authsession "myapp/internal/auth_session"
	"myapp/internal/events/common"
	equipmentdomain "myapp/internal/events/equipment"
	eventdomain "myapp/internal/events/event"
	"myapp/internal/events/menu"
	venuedomain "myapp/internal/events/venue"
	functionmodule "myapp/internal/function_module"
	apphandlers "myapp/internal/handlers"
	"myapp/internal/users"
	"myapp/pkg/logger"
	"net"
	"net/http"
	"net/smtp"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgconn"
	"github.com/julienschmidt/httprouter"
	"golang.org/x/crypto/bcrypt"
)

const (
	homeURL           = "/"
	loginURL          = "/login"
	loginVerifyURL    = "/login/verify"
	loginResendURL    = "/login/resend"
	registerURL       = "/register"
	registerVerifyURL = "/register/verify"
	registerResendURL = "/register/resend"
	logoutURL         = "/logout"
	staticURL         = "/static/*filepath"
	profileURL        = "/profile"
	authCookieName    = "auth_session"
	oldAuthCookieName = "auth_email"

	otpTTL         = 10 * time.Minute
	otpMaxAttempts = 5
	otpMaxResends  = 3
	sessionTTL     = 12 * time.Hour
	mailQueueSize  = 100
)

type MenuItemView struct {
	ID           int64
	Name         string
	ItemType     string
	CategoryID   int64
	CategoryName string
	RecipeText   string
	Unit         string
	CurrentPrice float64
	ProductURL   string
	Description  string
	IsActive     bool
	CreatedBy    int64
	Status       string
	ApprovedBy   *int64
	ApprovedAt   *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Ingredients  []MenuItemIngredientView
}

type MenuItemIngredientView struct {
	IngredientID    int64
	IngredientName  string
	IngredientUnit  string
	Quantity        float64
	PackageQuantity float64
	PackagePrice    float64
	CurrentPrice    float64
	ProductURL      string
}

type TemplateData struct {
	Title                  string
	Page                   string
	Error                  string
	Success                string
	User                   *users.User
	Events                 []*eventdomain.Event
	MenuItems              []*MenuItemView
	Categories             []*menu.MenuCategory
	Ingredients            []*menu.Ingredient
	Venues                 []*venuedomain.Venue
	SelectedVenue          int64
	Event                  *eventdomain.Event
	EventVenue             *venuedomain.EventVenue
	EventMenu              []*eventdomain.EventMenuItem
	EventEquipment         []*equipmentdomain.EventVenueEquipment
	EventIngredientActuals map[string]*eventdomain.EventItemIngredient
	EventEdit              bool
	EventActualCosts       bool
	SelectedMenu           map[int64]bool
	Calculation            *functionmodule.CalculationResult
	Form                   map[string]string
	FormErrors             map[string]string
	NeedsCode              bool
	MaskedEmail            string
	CountdownText          string
	IsAuthorized           bool
	IsAdmin                bool
	CanCreateVenue         bool
	DebugCode              string
}

type MailConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

type mailJob struct {
	toEmail string
	code    string
	flow    string
}

type handler struct {
	logger           *logger.Logger
	userService      *users.Service
	otpService       *authotp.Service
	sessionService   *authsession.Service
	menuService      *menu.Service
	eventService     *eventdomain.Service
	venueService     *venuedomain.Service
	equipmentService *equipmentdomain.Service
	calculationInput *functionmodule.EventInputBuilder
	staticDir        string
	mail             MailConfig
	mailQueue        chan mailJob
	isDebug          bool
}

func buildMenuItemViews(
	ctx context.Context,
	menuItems []*menu.MenuItem,
	categories []*menu.MenuCategory,
	ingredients []*menu.Ingredient,
	menuService *menu.Service,
) []*MenuItemView {
	categoryByID := make(map[int64]string, len(categories))
	for _, category := range categories {
		if category == nil {
			continue
		}
		categoryByID[category.ID] = category.Name
	}

	ingredientByID := make(map[int64]*menu.Ingredient, len(ingredients))
	for _, ingredient := range ingredients {
		if ingredient == nil {
			continue
		}
		ingredientByID[ingredient.ID] = ingredient
	}

	out := make([]*MenuItemView, 0, len(menuItems))

	for _, item := range menuItems {
		if item == nil {
			continue
		}

		recipeText := ""
		if item.RecipeText != nil {
			recipeText = *item.RecipeText
		}

		productURL := ""
		if item.ProductURL != nil {
			productURL = *item.ProductURL
		}

		description := ""
		if item.Description != nil {
			description = *item.Description
		}

		view := &MenuItemView{
			ID:           item.ID,
			Name:         item.Name,
			ItemType:     strings.ToLower(strings.TrimSpace(item.ItemType)),
			CategoryID:   item.CategoryID,
			CategoryName: categoryByID[item.CategoryID],
			RecipeText:   recipeText,
			Unit:         item.Unit,
			CurrentPrice: item.CurrentPrice,
			ProductURL:   productURL,
			Description:  description,
			IsActive:     item.IsActive,
			CreatedBy:    item.CreatedBy,
			Status:       item.Status,
			ApprovedBy:   item.ApprovedBy,
			ApprovedAt:   item.ApprovedAt,
			CreatedAt:    item.CreatedAt,
			UpdatedAt:    item.UpdatedAt,
			Ingredients:  []MenuItemIngredientView{},
		}

		ingredientLinks, err := menuService.ListMenuItemIngredients(ctx, item.ID)
		if err == nil {
			for _, link := range ingredientLinks {
				if link == nil {
					continue
				}

				ingredientView := MenuItemIngredientView{
					IngredientID: link.IngredientID,
					Quantity:     link.Quantity,
				}

				if ingredient, ok := ingredientByID[link.IngredientID]; ok && ingredient != nil {
					ingredientView.IngredientName = ingredient.Name
					ingredientView.IngredientUnit = ingredient.Unit
					ingredientView.PackageQuantity = ingredient.PackageQuantity
					ingredientView.PackagePrice = ingredient.PackagePrice
					ingredientView.CurrentPrice = ingredient.CurrentPrice

					if ingredient.ProductURL != nil {
						ingredientView.ProductURL = *ingredient.ProductURL
					} else {
						ingredientView.ProductURL = ""
					}
				}

				view.Ingredients = append(view.Ingredients, ingredientView)
			}
		}

		out = append(out, view)
	}

	return out
}

func NewHandler(
	userService *users.Service,
	otpService *authotp.Service,
	sessionService *authsession.Service,
	menuService *menu.Service,
	eventService *eventdomain.Service,
	venueService *venuedomain.Service,
	equipmentService *equipmentdomain.Service,
	isDebug bool,
	loger *logger.Logger,
	mail MailConfig,
) apphandlers.Handler {
	h := &handler{
		logger: loger.
			GetLoggerWithField("layer", "handler").
			GetLoggerWithField("domain", "web"),
		userService:      userService,
		otpService:       otpService,
		sessionService:   sessionService,
		menuService:      menuService,
		eventService:     eventService,
		venueService:     venueService,
		equipmentService: equipmentService,
		calculationInput: functionmodule.NewEventInputBuilder(eventService, venueService, menuService, equipmentService),
		staticDir:        filepath.Join("internal", "web", "static"),
		mail:             mail,
		mailQueue:        make(chan mailJob, mailQueueSize),
		isDebug:          isDebug,
	}
	go h.runMailWorker()
	return h
}

func (h *handler) Register(router *httprouter.Router) {
	router.ServeFiles(staticURL, http.Dir(h.staticDir))

	router.GET(registerURL, h.ShowRegister)
	router.POST(registerURL, h.StartRegister)
	router.POST(registerVerifyURL, h.ConfirmRegister)
	router.POST(registerResendURL, h.ResendRegisterCode)
	router.GET(profileURL, h.ShowProfile)

	router.GET(loginURL, h.ShowLogin)
	router.POST(loginURL, h.StartLogin)
	router.POST(loginVerifyURL, h.ConfirmLogin)
	router.POST(loginResendURL, h.ResendLoginCode)

	router.GET(homeURL, h.ShowHome)
	router.POST(logoutURL, h.Logout)
	router.GET("/menu", h.ShowMenu)
	router.GET("/venues", h.ShowVenues)
	router.GET("/events/new", h.ShowEventCreate)
	router.POST("/events", h.CreateEventFromWizard)
	router.POST("/events/calculate", h.CalculateEventPreview)
	router.GET("/events/view/:id", h.ShowEventCreated)
	router.POST("/events/view/:id", h.UpdateEventFromPage)
	router.POST("/events/delete/:id", h.DeleteEventFromProfile)
}

func (h *handler) ShowProfile(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	currentUser, err := h.currentUser(r)
	if err != nil {
		h.logger.WithError(err).Warn("failed to load current user from auth cookie")
		http.Redirect(w, r, loginURL, http.StatusSeeOther)
		return
	}

	events, err := h.eventService.ListEventsByAuthor(r.Context(), currentUser.ID, 100, 0)
	if err != nil {
		h.logger.WithError(err).Error("failed to load profile events")
		events = []*eventdomain.Event{}
	}

	h.render(w, http.StatusOK, "profile.gohtml", TemplateData{
		Title:        "Профиль",
		Page:         "profile",
		IsAuthorized: true,
		User:         currentUser,
		Events:       events,
	})
}

func (h *handler) ShowRegister(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	h.render(w, http.StatusOK, "register.gohtml", TemplateData{
		Title:      "Регистрация",
		Page:       "register",
		Form:       map[string]string{},
		FormErrors: map[string]string{},
	})
}

func (h *handler) StartRegister(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	h.cleanupOTPs(r.Context())
	h.cleanupSessions(r.Context())

	if err := r.ParseForm(); err != nil {
		h.render(w, http.StatusBadRequest, "register.gohtml", TemplateData{
			Title:      "Регистрация",
			Page:       "register",
			Error:      "Не удалось прочитать форму.",
			Form:       map[string]string{},
			FormErrors: map[string]string{},
		})
		return
	}

	form := h.registerFormFromRequest(r)
	form["code"] = ""

	formErrors := map[string]string{}

	if form["name"] == "" {
		formErrors["name"] = "Укажи имя."
	}

	if form["age"] == "" {
		formErrors["age"] = "Укажи возраст."
	}

	age, err := strconv.Atoi(form["age"])
	if form["age"] != "" && err != nil {
		formErrors["age"] = "Возраст должен быть числом."
	} else if err == nil && age <= 0 {
		formErrors["age"] = "Возраст должен быть больше 0."
	}

	if form["email"] == "" {
		formErrors["email"] = "Укажи email."
	}

	if form["password"] == "" {
		formErrors["password"] = "Укажи пароль."
	} else if len(form["password"]) < 8 {
		formErrors["password"] = "Пароль должен содержать минимум 8 символов."
	}

	if len(formErrors) > 0 {
		h.render(w, http.StatusBadRequest, "register.gohtml", TemplateData{
			Title:      "Регистрация",
			Page:       "register",
			Error:      "Исправь ошибки в форме.",
			Form:       form,
			FormErrors: formErrors,
		})
		return
	}

	_, err = h.userService.GetByEmail(r.Context(), form["email"])
	if err == nil {
		h.render(w, http.StatusBadRequest, "register.gohtml", TemplateData{
			Title:      "Регистрация",
			Page:       "register",
			Error:      "Пользователь с таким email уже существует.",
			Form:       form,
			FormErrors: map[string]string{"email": "Этот email уже занят."},
		})
		return
	}

	if !errors.Is(err, common.ErrNotFound) {
		h.logger.WithError(err).Error("check user by email failed")
		h.render(w, http.StatusInternalServerError, "register.gohtml", TemplateData{
			Title:      "Регистрация",
			Page:       "register",
			Error:      "Не удалось проверить email. Попробуй ещё раз.",
			Form:       form,
			FormErrors: map[string]string{},
		})
		return
	}

	code, err := generateOTP()
	if err != nil {
		h.logger.WithError(err).Error("generate register otp failed")
		h.render(w, http.StatusInternalServerError, "register.gohtml", TemplateData{
			Title:      "Регистрация",
			Page:       "register",
			Error:      "Не удалось сгенерировать код подтверждения.",
			Form:       form,
			FormErrors: map[string]string{},
		})
		return
	}

	if _, err = h.otpService.SaveCode(r.Context(), form["email"], authotp.PurposeRegistration, code, otpTTL); err != nil {
		h.logger.WithError(err).Error("save register otp failed")
		h.render(w, http.StatusInternalServerError, "register.gohtml", TemplateData{
			Title:      "Регистрация",
			Page:       "register",
			Error:      "Не удалось сохранить код подтверждения.",
			Form:       form,
			FormErrors: map[string]string{},
		})
		return
	}

	if err := h.enqueueVerificationCode(form["email"], code, "registration"); err != nil {
		h.logger.WithError(err).Error("send register otp failed")
		h.render(w, http.StatusInternalServerError, "register.gohtml", TemplateData{
			Title:      "Регистрация",
			Page:       "register",
			Error:      "Не удалось отправить код подтверждения на email.",
			Form:       form,
			FormErrors: map[string]string{},
		})
		return
	}

	h.logger.
		WithField("email", form["email"]).
		WithField("flow", "registration").
		WithField("debug_otp_code", h.debugOTPCode(code)).
		Info("verification code sent")

	h.render(w, http.StatusOK, "register.gohtml", TemplateData{
		Title:         "Подтверждение регистрации",
		Page:          "register",
		Success:       "Код подтверждения отправлен на указанный email.",
		Form:          form,
		FormErrors:    map[string]string{},
		NeedsCode:     true,
		MaskedEmail:   maskEmail(form["email"]),
		CountdownText: "Код действует 10 минут.",
		DebugCode:     h.debugOTPCode(code),
	})
}

func (h *handler) ConfirmRegister(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	h.cleanupOTPs(r.Context())

	if err := r.ParseForm(); err != nil {
		h.render(w, http.StatusBadRequest, "register.gohtml", TemplateData{
			Title:      "Подтверждение регистрации",
			Page:       "register",
			Error:      "Не удалось прочитать форму подтверждения.",
			Form:       map[string]string{},
			FormErrors: map[string]string{},
			NeedsCode:  true,
		})
		return
	}

	form := h.registerFormFromRequest(r)
	email := form["email"]
	code := form["code"]

	if code == "" {
		h.render(w, http.StatusBadRequest, "register.gohtml", TemplateData{
			Title:         "Подтверждение регистрации",
			Page:          "register",
			Error:         "Введи 6-значный код подтверждения.",
			Form:          form,
			FormErrors:    map[string]string{"code": "Укажи код из письма."},
			NeedsCode:     true,
			MaskedEmail:   maskEmail(email),
			CountdownText: "Код действует 10 минут.",
		})
		return
	}

	_, err := h.otpService.VerifyCode(r.Context(), email, authotp.PurposeRegistration, code)
	if err != nil {
		switch {
		case errors.Is(err, common.ErrNotFound):
			h.render(w, http.StatusBadRequest, "register.gohtml", TemplateData{
				Title:      "Регистрация",
				Page:       "register",
				Error:      "Код не найден или уже истёк. Запроси новый.",
				Form:       form,
				FormErrors: map[string]string{},
			})
			return

		case errors.Is(err, authotp.ErrAttemptsExceeded):
			h.render(w, http.StatusBadRequest, "register.gohtml", TemplateData{
				Title:      "Регистрация",
				Page:       "register",
				Error:      "Лимит попыток исчерпан. Запроси новый код.",
				Form:       form,
				FormErrors: map[string]string{},
			})
			return

		case errors.Is(err, authotp.ErrInvalidCode):
			h.render(w, http.StatusBadRequest, "register.gohtml", TemplateData{
				Title:         "Подтверждение регистрации",
				Page:          "register",
				Error:         "Код неверный. Проверь письмо и попробуй ещё раз.",
				Form:          form,
				FormErrors:    map[string]string{"code": "Неверный код."},
				NeedsCode:     true,
				MaskedEmail:   maskEmail(email),
				CountdownText: h.attemptsHint(r.Context(), email, authotp.PurposeRegistration),
			})
			return

		default:
			h.logger.WithError(err).Error("verify register otp failed")
			h.render(w, http.StatusInternalServerError, "register.gohtml", TemplateData{
				Title:         "Подтверждение регистрации",
				Page:          "register",
				Error:         "Не удалось проверить код. Попробуй ещё раз.",
				Form:          form,
				FormErrors:    map[string]string{},
				NeedsCode:     true,
				MaskedEmail:   maskEmail(email),
				CountdownText: "Код действует 10 минут.",
			})
			return
		}
	}

	age, err := strconv.Atoi(form["age"])
	if err != nil {
		h.render(w, http.StatusBadRequest, "register.gohtml", TemplateData{
			Title:         "Регистрация",
			Page:          "register",
			Error:         "Возраст указан некорректно.",
			Form:          form,
			FormErrors:    map[string]string{"age": "Возраст должен быть числом."},
			NeedsCode:     true,
			MaskedEmail:   maskEmail(email),
			CountdownText: "Исправь данные и запроси код заново.",
		})
		return
	}

	role := users.RoleUser

	existingUsers, err := h.userService.List(r.Context())
	if err != nil {
		h.logger.WithError(err).Error("list users before register confirm failed")
		h.render(w, http.StatusInternalServerError, "register.gohtml", TemplateData{
			Title:         "Регистрация",
			Page:          "register",
			Error:         "Не удалось завершить регистрацию.",
			Form:          form,
			FormErrors:    map[string]string{},
			NeedsCode:     true,
			MaskedEmail:   maskEmail(email),
			CountdownText: "Попробуй ещё раз.",
		})
		return
	}

	passwordHash, err := hashPassword(form["password"])
	if err != nil {
		h.logger.WithError(err).Error("hash password failed")
		h.render(w, http.StatusInternalServerError, "register.gohtml", TemplateData{
			Title:         "Подтверждение регистрации",
			Page:          "register",
			Error:         "Не удалось подготовить пароль. Попробуй ещё раз.",
			Form:          form,
			FormErrors:    map[string]string{},
			NeedsCode:     true,
			MaskedEmail:   maskEmail(email),
			CountdownText: "Код действует 10 минут.",
		})
		return
	}

	if len(existingUsers) == 0 {
		role = users.RoleAdmin
	}

	user := &users.User{
		Name:         form["name"],
		Age:          age,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
	}

	if err := h.userService.Create(r.Context(), user); err != nil {
		h.logger.WithError(err).Error("create user after verify failed")

		msg, fieldErrors := mapRegisterError(err)

		h.render(w, http.StatusBadRequest, "register.gohtml", TemplateData{
			Title:         "Регистрация",
			Page:          "register",
			Error:         msg,
			Form:          form,
			FormErrors:    fieldErrors,
			NeedsCode:     true,
			MaskedEmail:   maskEmail(email),
			CountdownText: "Код подтверждён, но регистрация не завершилась.",
		})
		return
	}

	if err := h.setAuthCookie(r.Context(), w, user.ID); err != nil {
		h.logger.WithError(err).Error("create register session failed")
		h.render(w, http.StatusInternalServerError, "register.gohtml", TemplateData{
			Title:      "Регистрация",
			Page:       "register",
			Error:      "Не удалось создать сессию. Попробуй войти ещё раз.",
			Form:       form,
			FormErrors: map[string]string{},
		})
		return
	}
	http.Redirect(w, r, profileURL, http.StatusSeeOther)
}

func (h *handler) ShowLogin(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	h.render(w, http.StatusOK, "login.gohtml", TemplateData{
		Title:      "Вход",
		Page:       "login",
		Form:       map[string]string{},
		FormErrors: map[string]string{},
	})
}

func (h *handler) ResendRegisterCode(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	h.cleanupOTPs(r.Context())

	if err := r.ParseForm(); err != nil {
		h.render(w, http.StatusBadRequest, "register.gohtml", TemplateData{
			Title:      "Регистрация",
			Page:       "register",
			Error:      "Не удалось прочитать форму.",
			Form:       map[string]string{},
			FormErrors: map[string]string{},
		})
		return
	}

	form := h.registerFormFromRequest(r)
	form["code"] = ""

	if form["email"] == "" {
		h.render(w, http.StatusBadRequest, "register.gohtml", TemplateData{
			Title:      "Регистрация",
			Page:       "register",
			Error:      "Email обязателен для повторной отправки кода.",
			Form:       form,
			FormErrors: map[string]string{"email": "Укажи email."},
		})
		return
	}

	code, err := generateOTP()
	if err != nil {
		h.logger.WithError(err).Error("generate resend register otp failed")
		h.render(w, http.StatusInternalServerError, "register.gohtml", TemplateData{
			Title:         "Подтверждение регистрации",
			Page:          "register",
			Error:         "Не удалось сгенерировать новый код.",
			Form:          form,
			FormErrors:    map[string]string{},
			NeedsCode:     true,
			MaskedEmail:   maskEmail(form["email"]),
			CountdownText: "Попробуй ещё раз.",
		})
		return
	}

	_, err = h.otpService.ResendCode(r.Context(), form["email"], authotp.PurposeRegistration, code, otpTTL, otpMaxResends)
	if err != nil {
		switch {
		case errors.Is(err, common.ErrNotFound):
			h.render(w, http.StatusBadRequest, "register.gohtml", TemplateData{
				Title:      "Регистрация",
				Page:       "register",
				Error:      "Активный код не найден или уже истёк. Запроси новый код через форму регистрации.",
				Form:       form,
				FormErrors: map[string]string{},
			})
			return

		case errors.Is(err, authotp.ErrResendLimitReached):
			h.render(w, http.StatusBadRequest, "register.gohtml", TemplateData{
				Title:         "Подтверждение регистрации",
				Page:          "register",
				Error:         "Лимит повторных отправок исчерпан.",
				Form:          form,
				FormErrors:    map[string]string{},
				NeedsCode:     true,
				MaskedEmail:   maskEmail(form["email"]),
				CountdownText: "Попробуй позже или начни регистрацию заново.",
			})
			return

		default:
			h.logger.WithError(err).Error("resend register otp failed")
			h.render(w, http.StatusInternalServerError, "register.gohtml", TemplateData{
				Title:         "Подтверждение регистрации",
				Page:          "register",
				Error:         "Не удалось подготовить новый код.",
				Form:          form,
				FormErrors:    map[string]string{},
				NeedsCode:     true,
				MaskedEmail:   maskEmail(form["email"]),
				CountdownText: "Попробуй ещё раз.",
			})
			return
		}
	}

	if err := h.enqueueVerificationCode(form["email"], code, "registration"); err != nil {
		h.logger.WithError(err).Error("send resend register otp failed")
		h.render(w, http.StatusInternalServerError, "register.gohtml", TemplateData{
			Title:         "Подтверждение регистрации",
			Page:          "register",
			Error:         "Не удалось отправить новый код на email.",
			Form:          form,
			FormErrors:    map[string]string{},
			NeedsCode:     true,
			MaskedEmail:   maskEmail(form["email"]),
			CountdownText: "Попробуй ещё раз.",
		})
		return
	}

	h.render(w, http.StatusOK, "register.gohtml", TemplateData{
		Title:         "Подтверждение регистрации",
		Page:          "register",
		Success:       "Новый код подтверждения отправлен.",
		Form:          form,
		FormErrors:    map[string]string{},
		NeedsCode:     true,
		MaskedEmail:   maskEmail(form["email"]),
		CountdownText: "Код действует 10 минут.",
		DebugCode:     h.debugOTPCode(code),
	})

	h.logger.
		WithField("email", form["email"]).
		WithField("flow", "registration").
		WithField("action", "resend").
		WithField("debug_otp_code", h.debugOTPCode(code)).
		Info("verification code resent")
}

func (h *handler) StartLogin(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	h.cleanupOTPs(r.Context())
	h.cleanupSessions(r.Context())

	if err := r.ParseForm(); err != nil {
		h.render(w, http.StatusBadRequest, "login.gohtml", TemplateData{
			Title:      "Вход",
			Page:       "login",
			Error:      "Не удалось прочитать форму.",
			Form:       map[string]string{},
			FormErrors: map[string]string{},
		})
		return
	}

	form := h.loginFormFromRequest(r)
	email := form["email"]
	form["code"] = ""

	if form["password"] == "" {
		h.render(w, http.StatusBadRequest, "login.gohtml", TemplateData{
			Title:      "Вход",
			Page:       "login",
			Error:      "Укажи пароль.",
			Form:       form,
			FormErrors: map[string]string{"password": "Пароль обязателен."},
		})
		return
	}

	if email == "" {
		h.render(w, http.StatusBadRequest, "login.gohtml", TemplateData{
			Title:      "Вход",
			Page:       "login",
			Error:      "Укажи email.",
			Form:       form,
			FormErrors: map[string]string{"email": "Email обязателен."},
		})
		return
	}

	user, err := h.userService.GetByEmail(r.Context(), email)
	if err != nil {
		if errors.Is(err, common.ErrNotFound) {
			h.render(w, http.StatusBadRequest, "login.gohtml", TemplateData{
				Title:      "Вход",
				Page:       "login",
				Error:      "Не удалось найти пользователя с таким email.",
				Form:       form,
				FormErrors: map[string]string{"email": "Проверь email или зарегистрируйся."},
			})
			return
		}

		h.logger.WithError(err).Error("get user by email before login failed")
		h.render(w, http.StatusInternalServerError, "login.gohtml", TemplateData{
			Title:      "Вход",
			Page:       "login",
			Error:      "Не удалось проверить пользователя. Попробуй ещё раз.",
			Form:       form,
			FormErrors: map[string]string{},
		})
		return
	}

	if err := checkPassword(user.PasswordHash, form["password"]); err != nil {
		h.render(w, http.StatusBadRequest, "login.gohtml", TemplateData{
			Title:      "Вход",
			Page:       "login",
			Error:      "Неверный email или пароль.",
			Form:       form,
			FormErrors: map[string]string{"password": "Проверь пароль."},
		})
		return
	}

	code, err := generateOTP()
	if err != nil {
		h.logger.WithError(err).Error("generate login otp failed")
		h.render(w, http.StatusInternalServerError, "login.gohtml", TemplateData{
			Title:      "Вход",
			Page:       "login",
			Error:      "Не удалось сгенерировать код подтверждения.",
			Form:       form,
			FormErrors: map[string]string{},
		})
		return
	}

	if _, err = h.otpService.SaveCode(r.Context(), email, authotp.PurposeLogin, code, otpTTL); err != nil {
		h.logger.WithError(err).Error("save login otp failed")
		h.render(w, http.StatusInternalServerError, "login.gohtml", TemplateData{
			Title:      "Вход",
			Page:       "login",
			Error:      "Не удалось сохранить код подтверждения.",
			Form:       form,
			FormErrors: map[string]string{},
		})
		return
	}

	if err := h.enqueueVerificationCode(email, code, "login"); err != nil {
		h.logger.WithError(err).Error("send login otp failed")
		h.render(w, http.StatusInternalServerError, "login.gohtml", TemplateData{
			Title:      "Вход",
			Page:       "login",
			Error:      "Не удалось отправить код подтверждения на email.",
			Form:       form,
			FormErrors: map[string]string{},
		})
		return
	}

	h.render(w, http.StatusOK, "login.gohtml", TemplateData{
		Title:         "Подтверждение входа",
		Page:          "login",
		Success:       "Код подтверждения отправлен на указанный email.",
		Form:          form,
		FormErrors:    map[string]string{},
		NeedsCode:     true,
		MaskedEmail:   maskEmail(email),
		CountdownText: "Код действует 10 минут.",
		DebugCode:     h.debugOTPCode(code),
	})

	h.logger.
		WithField("email", email).
		WithField("flow", "login").
		WithField("debug_otp_code", h.debugOTPCode(code)).
		Info("verification code sent")
}

func (h *handler) ConfirmLogin(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	h.cleanupOTPs(r.Context())

	if err := r.ParseForm(); err != nil {
		h.render(w, http.StatusBadRequest, "login.gohtml", TemplateData{
			Title:      "Подтверждение входа",
			Page:       "login",
			Error:      "Не удалось прочитать форму подтверждения.",
			Form:       map[string]string{},
			FormErrors: map[string]string{},
			NeedsCode:  true,
		})
		return
	}

	form := h.loginFormFromRequest(r)
	email := form["email"]
	code := form["code"]

	if code == "" {
		h.render(w, http.StatusBadRequest, "login.gohtml", TemplateData{
			Title:         "Подтверждение входа",
			Page:          "login",
			Error:         "Введи код подтверждения.",
			Form:          form,
			FormErrors:    map[string]string{"code": "Укажи код из письма."},
			NeedsCode:     true,
			MaskedEmail:   maskEmail(email),
			CountdownText: "Код действует 10 минут.",
		})
		return
	}

	_, err := h.otpService.VerifyCode(r.Context(), email, authotp.PurposeLogin, code)
	if err != nil {
		switch {
		case errors.Is(err, common.ErrNotFound):
			h.render(w, http.StatusBadRequest, "login.gohtml", TemplateData{
				Title:      "Вход",
				Page:       "login",
				Error:      "Код не найден или уже истёк. Запроси новый.",
				Form:       form,
				FormErrors: map[string]string{},
			})
			return

		case errors.Is(err, authotp.ErrAttemptsExceeded):
			h.render(w, http.StatusBadRequest, "login.gohtml", TemplateData{
				Title:      "Вход",
				Page:       "login",
				Error:      "Лимит попыток исчерпан. Запроси новый код.",
				Form:       form,
				FormErrors: map[string]string{},
			})
			return

		case errors.Is(err, authotp.ErrInvalidCode):
			h.render(w, http.StatusBadRequest, "login.gohtml", TemplateData{
				Title:         "Подтверждение входа",
				Page:          "login",
				Error:         "Код неверный. Попробуй ещё раз.",
				Form:          form,
				FormErrors:    map[string]string{"code": "Неверный код."},
				NeedsCode:     true,
				MaskedEmail:   maskEmail(email),
				CountdownText: h.attemptsHint(r.Context(), email, authotp.PurposeLogin),
			})
			return

		default:
			h.logger.WithError(err).Error("verify login otp failed")
			h.render(w, http.StatusInternalServerError, "login.gohtml", TemplateData{
				Title:         "Подтверждение входа",
				Page:          "login",
				Error:         "Не удалось проверить код. Попробуй ещё раз.",
				Form:          form,
				FormErrors:    map[string]string{},
				NeedsCode:     true,
				MaskedEmail:   maskEmail(email),
				CountdownText: "Код действует 10 минут.",
			})
			return
		}
	}

	h.logger.
		WithField("email", email).
		WithField("flow", "login").
		Info("verification code sent")

	user, err := h.userService.GetByEmail(r.Context(), email)
	if err != nil {
		h.logger.WithError(err).Error("get user after login verify failed")
		h.render(w, http.StatusInternalServerError, "login.gohtml", TemplateData{
			Title:      "Вход",
			Page:       "login",
			Error:      "Не удалось создать сессию. Попробуй войти ещё раз.",
			Form:       form,
			FormErrors: map[string]string{},
		})
		return
	}

	if err := h.setAuthCookie(r.Context(), w, user.ID); err != nil {
		h.logger.WithError(err).Error("create login session failed")
		h.render(w, http.StatusInternalServerError, "login.gohtml", TemplateData{
			Title:      "Вход",
			Page:       "login",
			Error:      "Не удалось создать сессию. Попробуй войти ещё раз.",
			Form:       form,
			FormErrors: map[string]string{},
		})
		return
	}
	http.Redirect(w, r, profileURL, http.StatusSeeOther)
}

func (h *handler) ResendLoginCode(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	h.cleanupOTPs(r.Context())

	if err := r.ParseForm(); err != nil {
		h.render(w, http.StatusBadRequest, "login.gohtml", TemplateData{
			Title:      "Вход",
			Page:       "login",
			Error:      "Не удалось прочитать форму.",
			Form:       map[string]string{},
			FormErrors: map[string]string{},
		})
		return
	}

	form := h.loginFormFromRequest(r)
	form["code"] = ""

	if form["email"] == "" {
		h.render(w, http.StatusBadRequest, "login.gohtml", TemplateData{
			Title:      "Вход",
			Page:       "login",
			Error:      "Email обязателен для повторной отправки кода.",
			Form:       form,
			FormErrors: map[string]string{"email": "Укажи email."},
		})
		return
	}

	code, err := generateOTP()
	if err != nil {
		h.logger.WithError(err).Error("generate resend login otp failed")
		h.render(w, http.StatusInternalServerError, "login.gohtml", TemplateData{
			Title:         "Подтверждение входа",
			Page:          "login",
			Error:         "Не удалось сгенерировать новый код.",
			Form:          form,
			FormErrors:    map[string]string{},
			NeedsCode:     true,
			MaskedEmail:   maskEmail(form["email"]),
			CountdownText: "Попробуй ещё раз.",
		})
		return
	}

	_, err = h.otpService.ResendCode(r.Context(), form["email"], authotp.PurposeLogin, code, otpTTL, otpMaxResends)
	if err != nil {
		switch {
		case errors.Is(err, common.ErrNotFound):
			h.render(w, http.StatusBadRequest, "login.gohtml", TemplateData{
				Title:      "Вход",
				Page:       "login",
				Error:      "Активный код не найден или уже истёк. Запроси новый код через форму входа.",
				Form:       form,
				FormErrors: map[string]string{},
			})
			return

		case errors.Is(err, authotp.ErrResendLimitReached):
			h.render(w, http.StatusBadRequest, "login.gohtml", TemplateData{
				Title:         "Подтверждение входа",
				Page:          "login",
				Error:         "Лимит повторных отправок исчерпан.",
				Form:          form,
				FormErrors:    map[string]string{},
				NeedsCode:     true,
				MaskedEmail:   maskEmail(form["email"]),
				CountdownText: "Попробуй позже или начни вход заново.",
			})
			return

		default:
			h.logger.WithError(err).Error("resend login otp failed")
			h.render(w, http.StatusInternalServerError, "login.gohtml", TemplateData{
				Title:         "Подтверждение входа",
				Page:          "login",
				Error:         "Не удалось подготовить новый код.",
				Form:          form,
				FormErrors:    map[string]string{},
				NeedsCode:     true,
				MaskedEmail:   maskEmail(form["email"]),
				CountdownText: "Попробуй ещё раз.",
			})
			return
		}
	}

	if err := h.enqueueVerificationCode(form["email"], code, "login"); err != nil {
		h.logger.WithError(err).Error("send resend login otp failed")
		h.render(w, http.StatusInternalServerError, "login.gohtml", TemplateData{
			Title:         "Подтверждение входа",
			Page:          "login",
			Error:         "Не удалось отправить новый код на email.",
			Form:          form,
			FormErrors:    map[string]string{},
			NeedsCode:     true,
			MaskedEmail:   maskEmail(form["email"]),
			CountdownText: "Попробуй ещё раз.",
		})
		return
	}

	h.render(w, http.StatusOK, "login.gohtml", TemplateData{
		Title:         "Подтверждение входа",
		Page:          "login",
		Success:       "Новый код подтверждения отправлен.",
		Form:          form,
		FormErrors:    map[string]string{},
		NeedsCode:     true,
		MaskedEmail:   maskEmail(form["email"]),
		CountdownText: "Код действует 10 минут.",
		DebugCode:     h.debugOTPCode(code),
	})

	h.logger.
		WithField("email", form["email"]).
		WithField("flow", "login").
		WithField("action", "resend").
		WithField("debug_otp_code", h.debugOTPCode(code)).
		Info("verification code resent")
}

func (h *handler) ShowHome(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	http.Redirect(w, r, profileURL, http.StatusSeeOther)
}

func (h *handler) Logout(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	h.clearAuthCookie(r, w)
	http.Redirect(w, r, loginURL, http.StatusSeeOther)
}

func (h *handler) render(w http.ResponseWriter, status int, page string, data TemplateData) {
	if data.Form == nil {
		data.Form = map[string]string{}
	}
	if data.FormErrors == nil {
		data.FormErrors = map[string]string{}
	}

	tmpl, err := template.ParseFiles(
		filepath.Join("internal", "web", "templates", "layout.gohtml"),
		filepath.Join("internal", "web", "templates", page),
	)
	if err != nil {
		h.logger.WithError(err).Error("parse template failed")
		http.Error(w, "template parse error", http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		h.logger.WithError(err).Error("render template failed")
		http.Error(w, "template render error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

func (h *handler) setAuthCookie(ctx context.Context, w http.ResponseWriter, userID int64) error {
	token, err := h.sessionService.Create(ctx, userID, sessionTTL)
	if err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     authCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   60 * 60 * 12,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     oldAuthCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	return nil
}

func (h *handler) clearAuthCookie(r *http.Request, w http.ResponseWriter) {
	if cookie, err := r.Cookie(authCookieName); err == nil {
		if err := h.sessionService.Delete(r.Context(), cookie.Value); err != nil {
			h.logger.WithError(err).Warn("delete auth session failed")
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     authCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     oldAuthCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func normalizeEmail(email string) string {
	return strings.TrimSpace(strings.ToLower(email))
}

func maskEmail(email string) string {
	email = normalizeEmail(email)

	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email
	}

	name := parts[0]
	domain := parts[1]

	if len(name) == 0 {
		return "***@" + domain
	}

	if len(name) <= 2 {
		return name[:1] + "***@" + domain
	}

	return name[:2] + "***@" + domain
}

func generateOTP() (string, error) {
	max := big.NewInt(1000000)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%06d", n.Int64()), nil
}

func mapRegisterError(err error) (string, map[string]string) {
	fieldErrors := map[string]string{}

	if err == nil {
		return "", fieldErrors
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			fieldErrors["email"] = "Пользователь с таким email уже существует."
			return "Исправьте ошибки в форме и попробуйте снова.", fieldErrors
		case "23514":
			return "Одно из полей не прошло проверку базы данных.", fieldErrors
		case "23502":
			return "Не все обязательные поля заполнены.", fieldErrors
		default:
			return "Не удалось сохранить пользователя. Попробуйте ещё раз.", fieldErrors
		}
	}

	switch err.Error() {
	case "user is nil":
		return "Форма отправлена некорректно.", fieldErrors
	case "user name is required":
		fieldErrors["name"] = "Укажите имя."
	case "user age must be greater than 0":
		fieldErrors["age"] = "Возраст должен быть больше 0."
	case "user email is required":
		fieldErrors["email"] = "Укажите email."
	case "invalid email format":
		fieldErrors["email"] = "Введите корректный email."
	case "user password is required":
		fieldErrors["password"] = "Введите пароль."
	case "user quantity event must be greater than or equal to 0":
		return "Количество мероприятий не может быть отрицательным.", fieldErrors
	case "user experience must be greater than or equal to 0":
		return "Опыт не может быть отрицательным.", fieldErrors
	case "invalid user role":
		return "Указана недопустимая роль пользователя.", fieldErrors
	default:
		return "Не удалось обработать форму. Проверьте введённые данные.", fieldErrors
	}

	return "Исправьте ошибки в форме и попробуйте снова.", fieldErrors
}
func (h *handler) enqueueVerificationCode(toEmail, code, flow string) error {
	job := mailJob{
		toEmail: normalizeEmail(toEmail),
		code:    code,
		flow:    flow,
	}
	if job.toEmail == "" || job.code == "" {
		return fmt.Errorf("mail job is incomplete")
	}

	select {
	case h.mailQueue <- job:
		h.logger.
			WithField("email", job.toEmail).
			WithField("flow", job.flow).
			Info("verification email queued")
		return nil
	default:
		return fmt.Errorf("mail queue is full")
	}
}

func (h *handler) runMailWorker() {
	for job := range h.mailQueue {
		if err := h.sendVerificationCode(job.toEmail, job.code, job.flow); err != nil {
			h.logger.
				WithError(err).
				WithField("email", job.toEmail).
				WithField("flow", job.flow).
				Error("async verification email send failed")
		}
	}
}

func (h *handler) sendVerificationCode(toEmail, code, flow string) error {
	if h.mail.Host == "" || h.mail.Port == 0 || h.mail.Username == "" || h.mail.Password == "" || h.mail.From == "" {
		if h.isDebug {
			h.logger.Warn("smtp config is incomplete in debug mode; using on-page otp code")
			return nil
		}
		return fmt.Errorf("smtp config is incomplete")
	}

	subject := "Ваш код подтверждения"

	actionText := "входа"
	if flow == "registration" {
		actionText = "регистрации"
	}

	body := fmt.Sprintf(
		"Здравствуйте!\r\n\r\nВаш код подтверждения для %s: %s\r\nКод действует 10 минут.\r\n\r\nЕсли это были не вы, просто проигнорируйте это письмо.\r\n",
		actionText,
		code,
	)

	message := []byte(
		"From: " + h.mail.From + "\r\n" +
			"To: " + toEmail + "\r\n" +
			"Subject: " + subject + "\r\n" +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/plain; charset=\"UTF-8\"\r\n\r\n" +
			body,
	)

	if err := h.sendSMTPMessage(toEmail, message); err != nil {
		if h.isDebug {
			h.logger.WithError(err).Warn("smtp send failed in debug mode; using on-page otp code")
			return nil
		}

		return err
	}

	return nil
}

func (h *handler) sendSMTPMessage(toEmail string, message []byte) error {
	addr := fmt.Sprintf("%s:%d", h.mail.Host, h.mail.Port)

	tlsConfig := &tls.Config{
		ServerName: h.mail.Host,
		MinVersion: tls.VersionTLS12,
	}

	var client *smtp.Client
	var err error

	if h.mail.Port == 465 {
		client, err = h.newImplicitTLSClient(addr, tlsConfig)
	} else {
		client, err = h.newStartTLSClient(addr, tlsConfig)
	}
	if err != nil {
		return err
	}
	defer client.Quit()

	auth := smtp.PlainAuth("", h.mail.Username, h.mail.Password, h.mail.Host)
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("smtp auth: %w", err)
	}

	if err := client.Mail(h.mail.From); err != nil {
		return fmt.Errorf("smtp mail from: %w", err)
	}

	if err := client.Rcpt(toEmail); err != nil {
		return fmt.Errorf("smtp rcpt to: %w", err)
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}

	if _, err := w.Write(message); err != nil {
		_ = w.Close()
		return fmt.Errorf("smtp write message: %w", err)
	}

	if err := w.Close(); err != nil {
		return fmt.Errorf("smtp close message: %w", err)
	}

	return nil
}

func (h *handler) newImplicitTLSClient(addr string, tlsConfig *tls.Config) (*smtp.Client, error) {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	conn, err := tls.DialWithDialer(dialer, "tcp", addr, tlsConfig)
	if err != nil {
		return nil, fmt.Errorf("smtp implicit tls connect: %w", err)
	}

	client, err := smtp.NewClient(conn, h.mail.Host)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("smtp client over tls: %w", err)
	}

	return client, nil
}

func (h *handler) newStartTLSClient(addr string, tlsConfig *tls.Config) (*smtp.Client, error) {
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("smtp connect: %w", err)
	}

	client, err := smtp.NewClient(conn, h.mail.Host)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("smtp client: %w", err)
	}

	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(tlsConfig); err != nil {
			_ = client.Close()
			return nil, fmt.Errorf("smtp starttls: %w", err)
		}
	}

	return client, nil
}

func (h *handler) cleanupOTPs(ctx context.Context) {
	if err := h.otpService.Cleanup(ctx); err != nil {
		h.logger.WithError(err).Warn("cleanup expired otps failed")
	}
}

func (h *handler) cleanupSessions(ctx context.Context) {
	if err := h.sessionService.Cleanup(ctx); err != nil {
		h.logger.WithError(err).Warn("cleanup expired sessions failed")
	}
}

func (h *handler) registerFormFromRequest(r *http.Request) map[string]string {
	return map[string]string{
		"name":     strings.TrimSpace(r.FormValue("name")),
		"age":      strings.TrimSpace(r.FormValue("age")),
		"email":    normalizeEmail(r.FormValue("email")),
		"password": r.FormValue("password"),
		"code":     strings.TrimSpace(r.FormValue("code")),
	}
}

func (h *handler) loginFormFromRequest(r *http.Request) map[string]string {
	return map[string]string{
		"email":    normalizeEmail(r.FormValue("email")),
		"password": r.FormValue("password"),
		"code":     strings.TrimSpace(r.FormValue("code")),
	}
}

func (h *handler) attemptsHint(ctx context.Context, email string, purpose authotp.Purpose) string {
	item, err := h.otpService.GetActive(ctx, email, purpose)
	if err != nil {
		return "Код действует 10 минут."
	}
	return fmt.Sprintf("Осталось попыток: %d.", item.AttemptsLeft)
}

func (h *handler) debugOTPCode(code string) string {
	if !h.isDebug {
		return ""
	}

	return code
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

func checkPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

func (h *handler) ShowMenu(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	currentUser, err := h.currentUser(r)
	if err != nil {
		h.logger.WithError(err).Warn("failed to load current user from auth cookie")
		http.Redirect(w, r, loginURL, http.StatusSeeOther)
		return
	}

	menuItems, err := h.menuService.ListMenuItems(r.Context(), 100, 0)
	if err != nil {
		h.logger.WithError(err).Error("failed to load menu items")
		menuItems = []*menu.MenuItem{}
	}

	categories, err := h.menuService.ListMenuCategories(r.Context(), 100, 0)
	if err != nil {
		h.logger.WithError(err).Error("failed to load categories")
		categories = []*menu.MenuCategory{}
	}

	ingredients, err := h.menuService.ListIngredients(r.Context(), 100, 0)
	if err != nil {
		h.logger.WithError(err).Error("failed to load ingredients")
		ingredients = []*menu.Ingredient{}
	}

	menuItemViews := buildMenuItemViews(
		r.Context(),
		menuItems,
		categories,
		ingredients,
		h.menuService,
	)

	h.render(w, http.StatusOK, "menu.gohtml", TemplateData{
		Title:        "Меню",
		Page:         "menu",
		IsAuthorized: true,
		IsAdmin:      strings.ToLower(strings.TrimSpace(string(currentUser.Role))) == "admin",
		MenuItems:    menuItemViews,
		Categories:   categories,
		Ingredients:  ingredients,
	})
}

func (h *handler) currentUser(r *http.Request) (*users.User, error) {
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
