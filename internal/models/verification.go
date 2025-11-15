package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Verification struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CertificateID primitive.ObjectID `bson:"certificate_id" json:"certificate_id"`
	VerifierID    primitive.ObjectID `bson:"verifier_id" json:"verifier_id"`
	Status        string             `bson:"status" json:"status"`
	Comment       string             `bson:"comment,omitempty" json:"comment,omitempty"`
	VerifiedAt    time.Time          `bson:"verified_at" json:"verified_at"`
}
