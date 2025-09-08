package session

import (
	"time"
)

type Session struct {
	Authenticated bool
	SignInTime    time.Time
}
