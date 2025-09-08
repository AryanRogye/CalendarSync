package session

import (
	"time"
)

type Session struct {
	Authenticated                           bool
	SignInTime                              time.Time
	AppleCalendarEmail                      string
	AppCalendarAppSpecificPasswordEncrypted string
	EncryptionKey                           []byte
}

func GetCurrentTime() time.Time {
	return time.Now()
}
