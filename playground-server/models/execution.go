package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Execution struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    primitive.ObjectID `bson:"user_id" json:"user_id"`
	Language  string             `bson:"language" json:"language"`
	Code      string             `bson:"code" json:"code"`
	Output    string             `bson:"output" json:"output"`
	Error     string             `bson:"error" json:"error"`
	Status    string             `bson:"status" json:"status"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}

type ExecuteRequest struct {
	Language string `json:"language" binding:"required"`
	Code     string `json:"code" binding:"required"`
}

type ExecuteResponse struct {
	Output string `json:"output"`
	Error  string `json:"error"`
	Status string `json:"status"`
}
