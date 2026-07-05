package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"_id"`
	Name      string             `bson:"name" json:"name"`
	Email     string             `bson:"email" json:"email"`
	Password  string             `bson:"password,omitempty" json:"-"`
	Role      string             `bson:"role" json:"role"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time          `bson:"updatedAt" json:"updatedAt"`
}

type PublicUser struct {
	ID        primitive.ObjectID `json:"_id"`
	Name      string             `json:"name"`
	Email     string             `json:"email"`
	Role      string             `json:"role"`
	CreatedAt time.Time          `json:"createdAt,omitempty"`
	UpdatedAt time.Time          `json:"updatedAt,omitempty"`
}

type Ticket struct {
	ID           primitive.ObjectID  `bson:"_id,omitempty" json:"_id"`
	Title        string              `bson:"title" json:"title"`
	Description  string              `bson:"description" json:"description"`
	Priority     string              `bson:"priority" json:"priority"`
	Status       string              `bson:"status" json:"status"`
	Owner        primitive.ObjectID  `bson:"owner" json:"owner"`
	AssignedTo   *primitive.ObjectID `bson:"assignedTo" json:"assignedTo"`
	InternalNote string              `bson:"internalNote" json:"internalNote"`
	CreatedAt    time.Time           `bson:"createdAt" json:"createdAt"`
	UpdatedAt    time.Time           `bson:"updatedAt" json:"updatedAt"`
}

type TicketResponse struct {
	ID           primitive.ObjectID `json:"_id"`
	Title        string             `json:"title"`
	Description  string             `json:"description"`
	Priority     string             `json:"priority"`
	Status       string             `json:"status"`
	Owner        *PublicUser        `json:"owner"`
	AssignedTo   *PublicUser        `json:"assignedTo"`
	InternalNote string             `json:"internalNote"`
	CreatedAt    time.Time          `json:"createdAt"`
	UpdatedAt    time.Time          `json:"updatedAt"`
}

type Comment struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"_id"`
	Ticket     primitive.ObjectID `bson:"ticket" json:"ticket"`
	Author     primitive.ObjectID `bson:"author" json:"author"`
	Body       string             `bson:"body" json:"body"`
	IsInternal bool               `bson:"isInternal" json:"isInternal"`
	CreatedAt  time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt  time.Time          `bson:"updatedAt" json:"updatedAt"`
}

type CommentResponse struct {
	ID         primitive.ObjectID `json:"_id"`
	Ticket     any                `json:"ticket"`
	Author     *PublicUser        `json:"author"`
	Body       string             `json:"body"`
	IsInternal bool               `json:"isInternal"`
	CreatedAt  time.Time          `json:"createdAt"`
	UpdatedAt  time.Time          `json:"updatedAt"`
}

func (u User) Public() PublicUser {
	return PublicUser{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		Role:      u.Role,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}
