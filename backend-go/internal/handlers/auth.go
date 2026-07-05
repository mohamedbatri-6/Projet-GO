package handlers

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"time"

	appmw "support-ticket-api-go/internal/middleware"
	"support-ticket-api-go/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

var emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

type authRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (a *App) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		errorJSON(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req authRequest
	if err := decodeJSON(r, &req); err != nil {
		errorJSON(w, http.StatusBadRequest, "Invalid request data")
		return
	}

	if strings.TrimSpace(req.Name) == "" || len(strings.TrimSpace(req.Name)) < 2 {
		errorJSON(w, http.StatusBadRequest, "Name must contain at least 2 characters")
		return
	}
	if !emailPattern.MatchString(strings.TrimSpace(req.Email)) {
		errorJSON(w, http.StatusBadRequest, "Email format is invalid")
		return
	}
	if len(req.Password) < 8 {
		errorJSON(w, http.StatusBadRequest, "Password must contain at least 8 characters")
		return
	}

	password, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	now := time.Now().UTC()
	user := models.User{
		ID:        primitive.NewObjectID(),
		Name:      strings.TrimSpace(req.Name),
		Email:     normalizeEmail(req.Email),
		Password:  string(password),
		Role:      "user",
		CreatedAt: now,
		UpdatedAt: now,
	}

	if _, err := a.Users.InsertOne(r.Context(), user); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			errorJSON(w, http.StatusConflict, "Resource already exists")
			return
		}
		errorJSON(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	a.issueAuthCookie(w, user)
	writeJSON(w, http.StatusCreated, map[string]models.PublicUser{"user": user.Public()})
}

func (a *App) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		errorJSON(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	if !a.Limiter.Allow(r.RemoteAddr) {
		errorJSON(w, http.StatusTooManyRequests, "Too many login attempts. Please try again later.")
		return
	}

	var req authRequest
	if err := decodeJSON(r, &req); err != nil {
		errorJSON(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}
	if !emailPattern.MatchString(strings.TrimSpace(req.Email)) || req.Password == "" {
		errorJSON(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	var user models.User
	err := a.Users.FindOne(r.Context(), bson.M{"email": normalizeEmail(req.Email)}).Decode(&user)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		errorJSON(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	a.issueAuthCookie(w, user)
	writeJSON(w, http.StatusOK, map[string]models.PublicUser{"user": user.Public()})
}

func (a *App) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		errorJSON(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   a.Config.NodeEnv == "production",
		MaxAge:   -1,
	})
	writeJSON(w, http.StatusOK, map[string]string{"message": "Logged out"})
}

func (a *App) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenValue := ""
		if cookie, err := r.Cookie("token"); err == nil {
			tokenValue = cookie.Value
		}
		if tokenValue == "" {
			tokenValue = bearerToken(r)
		}
		if tokenValue == "" {
			errorJSON(w, http.StatusUnauthorized, "Authentication required")
			return
		}

		claims := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(tokenValue, claims, func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, jwt.ErrTokenSignatureInvalid
			}
			return []byte(a.Config.JWTSecret), nil
		})
		if err != nil || !token.Valid {
			errorJSON(w, http.StatusUnauthorized, "Authentication required")
			return
		}

		id, ok := claims["id"].(string)
		if !ok {
			errorJSON(w, http.StatusUnauthorized, "Authentication required")
			return
		}

		userID, valid := objectID(id)
		if !valid {
			errorJSON(w, http.StatusUnauthorized, "Authentication required")
			return
		}

		var user models.User
		if err := a.Users.FindOne(r.Context(), bson.M{"_id": userID}).Decode(&user); err != nil {
			errorJSON(w, http.StatusUnauthorized, "Authentication required")
			return
		}

		next(w, r.WithContext(appmw.WithUser(r.Context(), user)))
	}
}

func requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := appmw.UserFromContext(r.Context())
		if !ok || user.Role != "admin" {
			errorJSON(w, http.StatusForbidden, "Admin access required")
			return
		}
		next(w, r)
	}
}

func (a *App) issueAuthCookie(w http.ResponseWriter, user models.User) {
	expiresAt := time.Now().Add(a.Config.JWTExpiresIn)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    user.ID.Hex(),
		"email": user.Email,
		"role":  user.Role,
		"exp":   expiresAt.Unix(),
	})

	value, _ := token.SignedString([]byte(a.Config.JWTSecret))
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   a.Config.NodeEnv == "production",
		Expires:  expiresAt,
		MaxAge:   int(a.Config.JWTExpiresIn.Seconds()),
	})
}

func authenticatedUser(ctx context.Context) models.User {
	user, _ := appmw.UserFromContext(ctx)
	return user
}
