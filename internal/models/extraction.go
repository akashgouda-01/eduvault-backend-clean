package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Extraction struct {
	ID            primitive.ObjectID     `bson:"_id,omitempty" json:"id"`
	CertificateID primitive.ObjectID     `bson:"certificate_id" json:"certificate_id"`
	RawText       string                 `bson:"raw_text" json:"raw_text"`
	Fields        map[string]interface{} `bson:"fields" json:"fields"`
	OCRError      string                 `bson:"ocr_error,omitempty" json:"ocr_error,omitempty"`
	CreatedAt     time.Time              `bson:"created_at" json:"created_at"`
}
