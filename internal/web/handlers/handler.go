package handlers

import (
	"html/template"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	apphandlers "myapp/internal/handlers"
	"myapp/internal/users"
	"myapp/pkg/logger"

	"github.com/julienschmidt/httprouter"
)

const (
	homeURL        = "/"
	loginURL       = "/login"
	loginVerifyURL = "/login/verify"
	registerURL    = "/register"
	staticURL      = "/static/*filepath"
)

type TemplateData struct {
	Title   string
	Page    string
	Error   string
	Success string
	User    *users.User
	Form    map[string]string
}

type handler struct {
	logger      *logger.Logger
	userService *users.Service
	templates   *template.Template
	staticDir   string
}

func NewHandler(userService *users.Service, loger *logger.Logger) apphandlers.Handler {
	return &handler{
		logger: loger.
			GetLoggerWithField("layer", "handler").
			GetLoggerWithField("domain", "web"),
		userService: userService,
		staticDir:   filepath.Join("internal", "web", "static"),
	}
}

func (h *handler) Register(router *httprouter.Router) {
	router.GET(homeURL, h.Home)

	router.GET(loginURL, h.ShowLogin)
	router.POST(loginURL, h.Login)

	router.GET(loginVerifyURL, h.ShowLoginVerify)
	router.POST(loginVerifyURL, h.VerifyLogin)

	router.GET(registerURL, h.ShowRegister)
	router.POST(registerURL, h.RegisterUser)

	router.Handler(http.MethodGet, staticURL, http.StripPrefix("/static/", http.FileServer(http.Dir(h.staticDir))))
}

func (h *handler) Home(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	data := TemplateData{
		Title: "Главная",
		Page:  "home",
	}
	h.render(w, http.StatusOK, "home.gohtml", data)
}

func (h *handler) ShowLogin(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	data := TemplateData{
		Title: "Вход",
		Page:  "login",
		Form: map[string]string{
			"email": "",
		},
	}
	h.render(w, http.StatusOK, "login.gohtml", data)
}

func (h *handler) Login(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if err := r.ParseForm(); err != nil {
		h.render(w, http.StatusBadRequest, "login.gohtml", TemplateData{
			Title: "Вход",
			Page:  "login",
			Error: "Не удалось обработать форму входа",
		})
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))

	data := TemplateData{
		Title:   "Вход",
		Page:    "login",
		Success: "Код подтверждения отправлен. Введи его на следующем шаге.",
		Form: map[string]string{
			"email": email,
		},
	}

	h.render(w, http.StatusOK, "login.gohtml", data)
}

func (h *handler) ShowLoginVerify(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	data := TemplateData{
		Title: "Подтверждение входа",
		Page:  "login",
		Form: map[string]string{
			"email": strings.TrimSpace(r.URL.Query().Get("email")),
			"code":  "",
		},
	}
	h.render(w, http.StatusOK, "login.gohtml", data)
}

func (h *handler) VerifyLogin(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if err := r.ParseForm(); err != nil {
		h.render(w, http.StatusBadRequest, "login.gohtml", TemplateData{
			Title: "Подтверждение входа",
			Page:  "login",
			Error: "Не удалось обработать код подтверждения",
		})
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))
	code := strings.TrimSpace(r.FormValue("code"))

	if email == "" || code == "" {
		h.render(w, http.StatusBadRequest, "login.gohtml", TemplateData{
			Title: "Подтверждение входа",
			Page:  "login",
			Error: "Укажи email и код подтверждения",
			Form: map[string]string{
				"email": email,
				"code":  code,
			},
		})
		return
	}

	http.Redirect(w, r, homeURL, http.StatusSeeOther)
}

func (h *handler) ShowRegister(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	data := TemplateData{
		Title: "Регистрация",
		Page:  "register",
		Form: map[string]string{
			"name":  "",
			"age":   "",
			"email": "",
			"phone": "",
		},
	}
	h.render(w, http.StatusOK, "register.gohtml", data)
}

func (h *handler) RegisterUser(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if err := r.ParseForm(); err != nil {
		h.render(w, http.StatusBadRequest, "register.gohtml", TemplateData{
			Title: "Регистрация",
			Page:  "register",
			Error: "Не удалось обработать форму регистрации",
		})
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	ageStr := strings.TrimSpace(r.FormValue("age"))
	email := strings.TrimSpace(r.FormValue("email"))
	phone := strings.TrimSpace(r.FormValue("phone"))

	form := map[string]string{
		"name":  name,
		"age":   ageStr,
		"email": email,
		"phone": phone,
	}

	if name == "" || email == "" {
		h.render(w, http.StatusBadRequest, "register.gohtml", TemplateData{
			Title: "Регистрация",
			Page:  "register",
			Error: "Имя и email обязательны",
			Form:  form,
		})
		return
	}

	age := 0
	if ageStr != "" {
		parsedAge, err := strconv.Atoi(ageStr)
		if err != nil || parsedAge < 0 {
			h.render(w, http.StatusBadRequest, "register.gohtml", TemplateData{
				Title: "Регистрация",
				Page:  "register",
				Error: "Возраст должен быть корректным числом",
				Form:  form,
			})
			return
		}
		age = parsedAge
	}

	existingUsers, err := h.userService.List(r.Context())
	if err != nil {
		h.logger.WithError(err).Error("get users list failed")
		h.render(w, http.StatusInternalServerError, "register.gohtml", TemplateData{
			Title: "Регистрация",
			Page:  "register",
			Error: "Не удалось проверить список пользователей",
			Form:  form,
		})
		return
	}

	role := users.RoleUser
	if len(existingUsers) == 0 {
		role = users.RoleAdmin
	}

	user := &users.User{
		Name:          name,
		Age:           age,
		Email:         email,
		Phone:         phone,
		QuantityEvent: 0,
		Experience:    0,
		Role:          role,
	}

	if err := h.userService.Create(r.Context(), user); err != nil {
		h.logger.WithError(err).WithField("email", email).Error("register user failed")
		h.render(w, http.StatusInternalServerError, "register.gohtml", TemplateData{
			Title: "Регистрация",
			Page:  "register",
			Error: "Не удалось зарегистрировать пользователя",
			Form:  form,
		})
		return
	}

	successMessage := "Пользователь успешно зарегистрирован"
	if role == users.RoleAdmin {
		successMessage = "Пользователь успешно зарегистрирован и получил роль admin"
	}

	h.render(w, http.StatusCreated, "register.gohtml", TemplateData{
		Title:   "Регистрация",
		Page:    "register",
		Success: successMessage,
		User:    user,
	})
}

func (h *handler) render(w http.ResponseWriter, status int, page string, data TemplateData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	if data.Form == nil {
		data.Form = map[string]string{}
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

	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		h.logger.WithError(err).Error("render template failed")
		http.Error(w, "template render error", http.StatusInternalServerError)
	}
}
