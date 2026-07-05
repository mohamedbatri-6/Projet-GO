package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"

	"support-ticket-api-go/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	allowedPriorities = map[string]bool{"low": true, "medium": true, "high": true}
	allowedStatuses   = map[string]bool{"open": true, "in_progress": true, "closed": true}
)

type ticketRequest struct {
	Title        *string          `json:"title"`
	Description  *string          `json:"description"`
	Priority     *string          `json:"priority"`
	Status       *string          `json:"status"`
	AssignedTo   *json.RawMessage `json:"assignedTo"`
	InternalNote *string          `json:"internalNote"`
}

type commentRequest struct {
	Body       string `json:"body"`
	IsInternal bool   `json:"isInternal"`
}

func (a *App) TicketsIndex(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.requireAuth(a.ListTickets)(w, r)
	case http.MethodPost:
		a.requireAuth(a.CreateTicket)(w, r)
	default:
		errorJSON(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (a *App) TicketsRoute(w http.ResponseWriter, r *http.Request) {
	parts := splitPath(r.URL.Path, "/api/tickets")
	if len(parts) == 0 {
		a.TicketsIndex(w, r)
		return
	}

	if len(parts) == 2 && parts[1] == "comments" && r.Method == http.MethodPost {
		a.requireAuth(func(w http.ResponseWriter, r *http.Request) {
			a.CreateComment(w, r, parts[0])
		})(w, r)
		return
	}

	if len(parts) != 1 {
		errorJSON(w, http.StatusNotFound, "Not found")
		return
	}

	switch r.Method {
	case http.MethodGet:
		a.requireAuth(func(w http.ResponseWriter, r *http.Request) {
			a.GetTicket(w, r, parts[0])
		})(w, r)
	case http.MethodPatch:
		a.requireAuth(func(w http.ResponseWriter, r *http.Request) {
			a.UpdateTicket(w, r, parts[0])
		})(w, r)
	case http.MethodDelete:
		a.requireAuth(func(w http.ResponseWriter, r *http.Request) {
			a.DeleteTicket(w, r, parts[0])
		})(w, r)
	default:
		errorJSON(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (a *App) ListTickets(w http.ResponseWriter, r *http.Request) {
	user := authenticatedUser(r.Context())
	filter := bson.M{}

	if search := strings.TrimSpace(r.URL.Query().Get("search")); search != "" {
		filter["$or"] = bson.A{
			bson.M{"title": primitive.Regex{Pattern: regexp.QuoteMeta(search), Options: "i"}},
			bson.M{"description": primitive.Regex{Pattern: regexp.QuoteMeta(search), Options: "i"}},
		}
	}

	if user.Role != "admin" || r.URL.Query().Get("mine") == "true" {
		filter["owner"] = user.ID
	}

	cursor, err := a.Tickets.Find(r.Context(), filter, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	defer cursor.Close(r.Context())

	tickets := []models.TicketResponse{}
	for cursor.Next(r.Context()) {
		var ticket models.Ticket
		if cursor.Decode(&ticket) == nil {
			tickets = append(tickets, a.populateTicket(r, ticket))
		}
	}

	writeJSON(w, http.StatusOK, tickets)
}

func (a *App) CreateTicket(w http.ResponseWriter, r *http.Request) {
	user := authenticatedUser(r.Context())

	var req ticketRequest
	if err := decodeJSON(r, &req); err != nil {
		errorJSON(w, http.StatusBadRequest, "Invalid request data")
		return
	}

	if req.Title == nil || len(strings.TrimSpace(*req.Title)) < 3 {
		errorJSON(w, http.StatusBadRequest, "Title must contain at least 3 characters")
		return
	}
	if req.Description == nil || len(strings.TrimSpace(*req.Description)) < 5 {
		errorJSON(w, http.StatusBadRequest, "Description must contain at least 5 characters")
		return
	}

	priority := "medium"
	if req.Priority != nil {
		if !allowedPriorities[*req.Priority] {
			errorJSON(w, http.StatusBadRequest, "Priority is invalid")
			return
		}
		priority = *req.Priority
	}

	now := time.Now().UTC()
	ticket := models.Ticket{
		ID:           primitive.NewObjectID(),
		Title:        strings.TrimSpace(*req.Title),
		Description:  strings.TrimSpace(*req.Description),
		Priority:     priority,
		Status:       "open",
		Owner:        user.ID,
		AssignedTo:   nil,
		InternalNote: "",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if _, err := a.Tickets.InsertOne(r.Context(), ticket); err != nil {
		errorJSON(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	writeJSON(w, http.StatusCreated, a.populateTicket(r, ticket))
}

func (a *App) GetTicket(w http.ResponseWriter, r *http.Request, rawID string) {
	ticket, ok := a.findReadableTicket(w, r, rawID)
	if !ok {
		return
	}

	filter := bson.M{"ticket": ticket.ID}
	if authenticatedUser(r.Context()).Role != "admin" {
		filter["isInternal"] = false
	}

	cursor, err := a.Comments.Find(r.Context(), filter, options.Find().SetSort(bson.D{{Key: "createdAt", Value: 1}}))
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	defer cursor.Close(r.Context())

	comments := []models.CommentResponse{}
	for cursor.Next(r.Context()) {
		var comment models.Comment
		if cursor.Decode(&comment) == nil {
			comments = append(comments, a.populateComment(r, comment, false))
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ticket":   a.populateTicket(r, ticket),
		"comments": comments,
	})
}

func (a *App) UpdateTicket(w http.ResponseWriter, r *http.Request, rawID string) {
	user := authenticatedUser(r.Context())
	ticket, ok := a.findReadableTicket(w, r, rawID)
	if !ok {
		return
	}

	var req ticketRequest
	if err := decodeJSON(r, &req); err != nil {
		errorJSON(w, http.StatusBadRequest, "Invalid request data")
		return
	}

	update := bson.M{"updatedAt": time.Now().UTC()}
	if ticket.Owner == user.ID {
		if req.Title != nil {
			if len(strings.TrimSpace(*req.Title)) < 3 {
				errorJSON(w, http.StatusBadRequest, "Title must contain at least 3 characters")
				return
			}
			update["title"] = strings.TrimSpace(*req.Title)
		}
		if req.Description != nil {
			if len(strings.TrimSpace(*req.Description)) < 5 {
				errorJSON(w, http.StatusBadRequest, "Description must contain at least 5 characters")
				return
			}
			update["description"] = strings.TrimSpace(*req.Description)
		}
		if req.Priority != nil {
			if !allowedPriorities[*req.Priority] {
				errorJSON(w, http.StatusBadRequest, "Priority is invalid")
				return
			}
			update["priority"] = *req.Priority
		}
	}

	if user.Role == "admin" {
		if req.Status != nil {
			if !allowedStatuses[*req.Status] {
				errorJSON(w, http.StatusBadRequest, "Status is invalid")
				return
			}
			update["status"] = *req.Status
		}
		if req.AssignedTo != nil {
			if string(*req.AssignedTo) == "null" {
				update["assignedTo"] = nil
			} else {
				var assignedTo string
				if err := json.Unmarshal(*req.AssignedTo, &assignedTo); err != nil {
					errorJSON(w, http.StatusBadRequest, "Invalid request data")
					return
				}
				id, valid := objectID(assignedTo)
				if !valid {
					errorJSON(w, http.StatusBadRequest, "Invalid request data")
					return
				}
				update["assignedTo"] = id
			}
		}
		if req.InternalNote != nil {
			update["internalNote"] = strings.TrimSpace(*req.InternalNote)
		}
	}

	if _, err := a.Tickets.UpdateByID(r.Context(), ticket.ID, bson.M{"$set": update}); err != nil {
		errorJSON(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	var updated models.Ticket
	if err := a.Tickets.FindOne(r.Context(), bson.M{"_id": ticket.ID}).Decode(&updated); err != nil {
		errorJSON(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	writeJSON(w, http.StatusOK, a.populateTicket(r, updated))
}

func (a *App) DeleteTicket(w http.ResponseWriter, r *http.Request, rawID string) {
	ticket, ok := a.findReadableTicket(w, r, rawID)
	if !ok {
		return
	}

	_, _ = a.Tickets.DeleteOne(r.Context(), bson.M{"_id": ticket.ID})
	_, _ = a.Comments.DeleteMany(r.Context(), bson.M{"ticket": ticket.ID})
	writeJSON(w, http.StatusOK, map[string]string{"message": "Ticket deleted"})
}

func (a *App) CreateComment(w http.ResponseWriter, r *http.Request, rawID string) {
	user := authenticatedUser(r.Context())
	ticket, ok := a.findReadableTicket(w, r, rawID)
	if !ok {
		return
	}

	var req commentRequest
	if err := decodeJSON(r, &req); err != nil {
		errorJSON(w, http.StatusBadRequest, "Invalid request data")
		return
	}
	if strings.TrimSpace(req.Body) == "" {
		errorJSON(w, http.StatusBadRequest, "Comment body is required")
		return
	}

	now := time.Now().UTC()
	comment := models.Comment{
		ID:         primitive.NewObjectID(),
		Ticket:     ticket.ID,
		Author:     user.ID,
		Body:       strings.TrimSpace(req.Body),
		IsInternal: user.Role == "admin" && req.IsInternal,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if _, err := a.Comments.InsertOne(r.Context(), comment); err != nil {
		errorJSON(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	writeJSON(w, http.StatusCreated, a.populateComment(r, comment, false))
}

func (a *App) findReadableTicket(w http.ResponseWriter, r *http.Request, rawID string) (models.Ticket, bool) {
	id, valid := objectID(rawID)
	if !valid {
		errorJSON(w, http.StatusNotFound, "Ticket not found")
		return models.Ticket{}, false
	}

	var ticket models.Ticket
	if err := a.Tickets.FindOne(r.Context(), bson.M{"_id": id}).Decode(&ticket); err != nil {
		errorJSON(w, http.StatusNotFound, "Ticket not found")
		return models.Ticket{}, false
	}

	user := authenticatedUser(r.Context())
	if user.Role != "admin" && ticket.Owner != user.ID {
		errorJSON(w, http.StatusNotFound, "Ticket not found")
		return models.Ticket{}, false
	}

	return ticket, true
}

func (a *App) populateTicket(r *http.Request, ticket models.Ticket) models.TicketResponse {
	owner := a.publicUserByID(r, ticket.Owner)
	var assignedTo *models.PublicUser
	if ticket.AssignedTo != nil {
		assignedTo = a.publicUserByID(r, *ticket.AssignedTo)
	}

	return models.TicketResponse{
		ID:           ticket.ID,
		Title:        ticket.Title,
		Description:  ticket.Description,
		Priority:     ticket.Priority,
		Status:       ticket.Status,
		Owner:        owner,
		AssignedTo:   assignedTo,
		InternalNote: ticket.InternalNote,
		CreatedAt:    ticket.CreatedAt,
		UpdatedAt:    ticket.UpdatedAt,
	}
}

func (a *App) populateComment(r *http.Request, comment models.Comment, ticketAsObject bool) models.CommentResponse {
	ticketValue := any(comment.Ticket)
	if ticketAsObject {
		var ticket models.Ticket
		if err := a.Tickets.FindOne(r.Context(), bson.M{"_id": comment.Ticket}).Decode(&ticket); err == nil {
			ticketValue = map[string]any{
				"_id":      ticket.ID,
				"title":    ticket.Title,
				"status":   ticket.Status,
				"priority": ticket.Priority,
			}
		}
	}

	return models.CommentResponse{
		ID:         comment.ID,
		Ticket:     ticketValue,
		Author:     a.publicUserByID(r, comment.Author),
		Body:       comment.Body,
		IsInternal: comment.IsInternal,
		CreatedAt:  comment.CreatedAt,
		UpdatedAt:  comment.UpdatedAt,
	}
}

func (a *App) publicUserByID(r *http.Request, id primitive.ObjectID) *models.PublicUser {
	var user models.User
	if err := a.Users.FindOne(r.Context(), bson.M{"_id": id}).Decode(&user); err != nil {
		return nil
	}
	public := user.Public()
	return &public
}
