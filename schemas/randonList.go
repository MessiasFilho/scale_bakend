package schemas

import "time"

type ScaleList struct {
	ID        int         `json:"id" gorm:"primaryKey"`
	Items     []ScaleItem `json:"scale_list" gorm:"foreignKey:ScaleListID"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

type ScaleItem struct {
	ID          int       `json:"id" gorm:"primaryKey"`
	ScaleListID int       `json:"scale_list_id" gorm:"index;not null"`
	MemberID    int       `json:"member_id" gorm:"not null"`
	AtividadeID int       `json:"atividade_id" gorm:"not null"`
	Member      Member    `json:"member" gorm:"foreignKey:MemberID"`
	Atividade   Atividade `json:"atividade" gorm:"foreignKey:AtividadeID"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
