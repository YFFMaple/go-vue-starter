package model

import (
	"time"

	"starter/common/pagination"
)

const (
	NoticeList         = "system:notice:list"
	NoticePublish      = "system:notice:publish"
	NoticeTitleLimit   = 120
	NoticeContentLimit = 2000
)

type Notice struct {
	ID          uint64    `json:"id,string"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	PublisherID uint64    `json:"publisherId,string"`
	CreatedAt   time.Time `json:"createdAt"`
	IsRead      bool      `json:"isRead" gorm:"->"`
}

type NoticePage = pagination.Page[Notice]
