package model

import "time"

var Models = []any{}

func init() {
	Models = append(Models, &Paste{})

}

type Paste struct {
	ID        uint      `gorm:"primarykey" json:"-"`
	Slug      string    `gorm:"uniqueIndex;size:12;not null" json:"slug"`
	IV        string    `gorm:"size:24;not null" json:"iv"`
	Salt      string    `gorm:"size:24;not null" json:"salt"`
	Data      string    `gorm:"type:text;not null" json:"data"`
	Mode      string    `gorm:"type:varchar(10);check:mode IN ('ephemeral','password')" json:"mode"`
	ExpiresAt time.Time `gorm:"index" json:"expires_at"`
	MaxViews  int       `gorm:"default:1" json:"max_views"`
	Views     int       `gorm:"default:0" json:"-"`
	CreatedAt time.Time `json:"created_at"`
}
