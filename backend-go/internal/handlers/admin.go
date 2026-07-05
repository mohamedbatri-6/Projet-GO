package handlers

import (
	"net/http"

	"support-ticket-api-go/internal/models"

	"go.mongodb.org/mongo-driver/bson"
)

func (a *App) AdminStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		errorJSON(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	a.requireAuth(requireAdmin(a.adminStats))(w, r)
}

func (a *App) adminStats(w http.ResponseWriter, r *http.Request) {
	users := []models.PublicUser{}
	userCursor, err := a.Users.Find(r.Context(), bson.M{})
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	defer userCursor.Close(r.Context())
	for userCursor.Next(r.Context()) {
		var user models.User
		if userCursor.Decode(&user) == nil {
			users = append(users, user.Public())
		}
	}

	tickets := []models.TicketResponse{}
	ticketCursor, err := a.Tickets.Find(r.Context(), bson.M{})
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	defer ticketCursor.Close(r.Context())
	for ticketCursor.Next(r.Context()) {
		var ticket models.Ticket
		if ticketCursor.Decode(&ticket) == nil {
			tickets = append(tickets, a.populateTicket(r, ticket))
		}
	}

	comments := []models.CommentResponse{}
	commentCursor, err := a.Comments.Find(r.Context(), bson.M{})
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	defer commentCursor.Close(r.Context())
	for commentCursor.Next(r.Context()) {
		var comment models.Comment
		if commentCursor.Decode(&comment) == nil {
			comments = append(comments, a.populateComment(r, comment, true))
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"requestedBy": authenticatedUser(r.Context()).Public(),
		"counts": map[string]int{
			"users":    len(users),
			"tickets":  len(tickets),
			"comments": len(comments),
		},
		"users":    users,
		"tickets":  tickets,
		"comments": comments,
	})
}
