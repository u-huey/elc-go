package domain

import "time"

type Rejection struct {
	ID         string
	ProductID  string
	RevisionID *string
	Reason     string
	RejectedBy *string
	RejectedAt time.Time
}

func NewRejection(productID string, revisionID *string, reason string, rejectedBy *string) Rejection {
	return Rejection{
		ProductID:  productID,
		RevisionID: revisionID,
		Reason:     reason,
		RejectedBy: rejectedBy,
		RejectedAt: time.Now(),
	}
}
