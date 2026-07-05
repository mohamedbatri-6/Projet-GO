package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"support-ticket-api-go/internal/config"
	"support-ticket-api-go/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	cfg := config.Load()
	db, disconnect, err := config.Connect(context.Background(), cfg.MongoURI)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer func() {
		if err := disconnect(context.Background()); err != nil {
			log.Printf("Database disconnect failed: %v", err)
		}
	}()

	users := db.Collection("users")
	tickets := db.Collection("tickets")
	comments := db.Collection("comments")

	_, _ = users.DeleteMany(context.Background(), bson.M{})
	_, _ = tickets.DeleteMany(context.Background(), bson.M{})
	_, _ = comments.DeleteMany(context.Background(), bson.M{})

	user1 := newUser("Alice User", "user1@example.com", "User1Secure!2026", "user")
	user2 := newUser("Bob User", "user2@example.com", "User2Secure!2026", "user")
	admin := newUser("Admin Support", "admin@example.com", "AdminSecure!2026", "admin")

	if _, err := users.InsertMany(context.Background(), []any{user1, user2, admin}); err != nil {
		log.Fatal(err)
	}

	now := time.Now().UTC()
	ticket1 := models.Ticket{
		ID:           primitive.NewObjectID(),
		Title:        "Demande de mise a jour du profil",
		Description:  "Je souhaite modifier les informations affichees sur mon profil utilisateur.",
		Priority:     "medium",
		Status:       "open",
		Owner:        user1.ID,
		AssignedTo:   &admin.ID,
		InternalNote: "Verifier les informations avant validation.",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	ticket2 := models.Ticket{
		ID:           primitive.NewObjectID(),
		Title:        "Question sur les options du compte",
		Description:  "Je voudrais recevoir plus de details sur les options disponibles pour mon compte.",
		Priority:     "medium",
		Status:       "in_progress",
		Owner:        user2.ID,
		AssignedTo:   &admin.ID,
		InternalNote: "Repondre avec la liste des options actives.",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	ticket3 := models.Ticket{
		ID:           primitive.NewObjectID(),
		Title:        "Demande de suivi de dossier",
		Description:  "Je souhaite obtenir une mise a jour sur le suivi de mon dossier.",
		Priority:     "low",
		Status:       "open",
		Owner:        user1.ID,
		AssignedTo:   nil,
		InternalNote: "Demande simple de suivi.",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if _, err := tickets.InsertMany(context.Background(), []any{ticket1, ticket2, ticket3}); err != nil {
		log.Fatal(err)
	}

	seedComments := []any{
		models.Comment{
			ID:         primitive.NewObjectID(),
			Ticket:     ticket1.ID,
			Author:     user1.ID,
			Body:       "Bonjour, pouvez-vous prendre en compte ma demande ?",
			IsInternal: false,
			CreatedAt:  now,
			UpdatedAt:  now,
		},
		models.Comment{
			ID:         primitive.NewObjectID(),
			Ticket:     ticket2.ID,
			Author:     user2.ID,
			Body:       "Merci pour les informations.",
			IsInternal: false,
			CreatedAt:  now,
			UpdatedAt:  now,
		},
		models.Comment{
			ID:         primitive.NewObjectID(),
			Ticket:     ticket2.ID,
			Author:     admin.ID,
			Body:       "Note interne visible dans la version vulnerable.",
			IsInternal: true,
			CreatedAt:  now,
			UpdatedAt:  now,
		},
	}

	if _, err := comments.InsertMany(context.Background(), seedComments); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Seed complete")
	fmt.Println("role,email,password")
	fmt.Println("user,user1@example.com,User1Secure!2026")
	fmt.Println("user,user2@example.com,User2Secure!2026")
	fmt.Println("admin,admin@example.com,AdminSecure!2026")
}

func newUser(name, email, password, role string) models.User {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		log.Fatal(err)
	}

	now := time.Now().UTC()
	return models.User{
		ID:        primitive.NewObjectID(),
		Name:      name,
		Email:     email,
		Password:  string(hash),
		Role:      role,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
