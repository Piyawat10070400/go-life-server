package models

import "time"

type DrinkLog struct {
	ID        uint `gorm:"primaryKey"`
	DrinkTime time.Time
}

type ReminderState struct {
	Running  bool
	StopChan chan bool
}

var Reminder = ReminderState{
	Running:  false,
	StopChan: make(chan bool),
}
