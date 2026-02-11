package model

type ShowtimeStatus string

const (
	ShowtimeAvailable ShowtimeStatus = "available"
	ShowtimeOver      ShowtimeStatus = "over"
	ShowtimeCancelled ShowtimeStatus = "cancelled"
)
