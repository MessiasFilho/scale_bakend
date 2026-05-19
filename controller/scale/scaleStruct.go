package controller

type SaveScaleItemInput struct {
	MemberID    int `json:"member_id"`
	AtividadeID int `json:"atividade_id"`
}

type SaveScaleRequest struct {
	Items []SaveScaleItemInput `json:"items"`
}
