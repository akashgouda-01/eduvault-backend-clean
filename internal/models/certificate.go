package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Certificate struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UploaderID primitive.ObjectID `bson:"uploader_id" json:"uploader_id"`
	FilePath   string             `bson:"file_path" json:"file_path"`
	Status     string             `bson:"status" json:"status"`
	ReportURL  string             `bson:"report_url,omitempty" json:"report_url,omitempty"`
	CreatedAt  time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt  time.Time          `bson:"updated_at" json:"updated_at"`
}
