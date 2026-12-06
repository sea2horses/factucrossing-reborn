package internal

import "time"

const (
	JWT_Access_Timeout  time.Duration = time.Minute * 15
	JWT_Refresh_Timeout time.Duration = time.Hour * 3
)
