package domain

import (
	"crypto/md5"

	"github.com/google/uuid"
)

func URLDecisionID(path string) string {
	return uuid.UUID(md5.Sum([]byte(path))).String()
}
