package controller

import (
	"scale_backend/schemas"
	"time"
)

type MemberRequest struct {
	Name string `json:"name"`
	Fone string `json:"fone"`
}

type MemberResponse struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Fone      string    `json:"fone"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UpdateMemberRequest struct {
	Name   string `json:"name"`
	Fone   string `json:"fone"`
	Status string `json:"status"`
}

type MemberAtividadeItem struct {
	Member    schemas.Member    `json:"member"`
	Atividade schemas.Atividade `json:"atividade"`
}
