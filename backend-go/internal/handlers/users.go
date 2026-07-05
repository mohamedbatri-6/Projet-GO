package handlers

import (
	"net/http"
	"strings"
	"time"

	appmw "support-ticket-api-go/internal/middleware"
	"support-ticket-api-go/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

type updateMeRequest struct {
	Name     *string `json:"name"`
	Email    *string `json:"email"`
	Password *string `json:"password"`
}

func (a *App) UsersRoute(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api/users/me" {
		switch r.Method {
		case http.MethodGet:
			a.requireAuth(a.Me)(w, r)
		case http.MethodPatch:
			a.requireAuth(a.UpdateMe)(w, r)
		default:
			errorJSON(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	errorJSON(w, http.StatusNotFound, "Not found")
}

func (a *App) Me(w http.ResponseWriter, r *http.Request) {
	user := authenticatedUser(r.Context())
	writeJSON(w, http.StatusOK, user.Public())
}

func (a *App) UpdateMe(w http.ResponseWriter, r *http.Request) {
	current := authenticatedUser(r.Context())

	var req updateMeRequest
	if err := decodeJSON(r, &req); err != nil {
		errorJSON(w, http.StatusBadRequest, "Invalid request data")
		return
	}

	update := bson.M{"updatedAt": time.Now().UTC()}
	if req.Name != nil {
		if len(strings.TrimSpace(*req.Name)) < 2 {
			errorJSON(w, http.StatusBadRequest, "Name must contain at least 2 characters")
			return
		}
		update["name"] = strings.TrimSpace(*req.Name)
	}
	if req.Email != nil {
		if !emailPattern.MatchString(strings.TrimSpace(*req.Email)) {
			errorJSON(w, http.StatusBadRequest, "Email format is invalid")
			return
		}
		update["email"] = normalizeEmail(*req.Email)
	}
	if req.Password != nil {
		if len(*req.Password) < 8 {
			errorJSON(w, http.StatusBadRequest, "Password must contain at least 8 characters")
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), 12)
		if err != nil {
			errorJSON(w, http.StatusInternalServerError, "Internal server error")
			return
		}
		update["password"] = string(hash)
	}

	_, err := a.Users.UpdateByID(r.Context(), current.ID, bson.M{"$set": update})
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			errorJSON(w, http.StatusConflict, "Resource already exists")
			return
		}
		errorJSON(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	var user models.User
	if err := a.Users.FindOne(r.Context(), bson.M{"_id": current.ID}).Decode(&user); err != nil {
		errorJSON(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	writeJSON(w, http.StatusOK, user.Public())
}

func (a *App) UsersIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		errorJSON(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	a.requireAuth(requireAdmin(a.ListUsers))(w, r)
}

func (a *App) ListUsers(w http.ResponseWriter, r *http.Request) {
	cursor, err := a.Users.Find(r.Context(), bson.M{})
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	defer cursor.Close(r.Context())

	users := []models.PublicUser{}
	for cursor.Next(r.Context()) {
		var user models.User
		if cursor.Decode(&user) == nil {
			users = append(users, user.Public())
		}
	}
	writeJSON(w, http.StatusOK, users)
}

func userFromContext(r *http.Request) (models.User, bool) {
	return appmw.UserFromContext(r.Context())
}
