package auth

import (
	"context"
	"time"
)

type Mailer interface {
	SendVerificationEmail(ctx context.Context, to, name, code string, expiresAt time.Time) error
}
