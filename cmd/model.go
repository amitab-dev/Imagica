package main

import (
	"time"
	"uuid"
)

type Admin struct {
	id        uuid.UUID `gorm:"primaryKey"`
	username  string    `gorm:"unique"`
	password  string
	createdAt time.Time `gorm:"<-:false"`
	updatedAt time.Time
}
