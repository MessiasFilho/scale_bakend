package scaleassign

import (
	"fmt"
	"math/rand"
	"strings"

	"scale_backend/schemas"

	"gorm.io/gorm"
)

type ActivityKind string

const (
	KindSolido  ActivityKind = "solido"
	KindLiquido ActivityKind = "liquido"
	KindOther   ActivityKind = "other"
)

type MemberBlocks struct {
	Solido  map[int]bool
	Liquido map[int]bool
}

type Pair struct {
	Member    schemas.Member
	Atividade schemas.Atividade
}

func normalizeActivityName(name string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	replacer := strings.NewReplacer(
		"á", "a", "à", "a", "ã", "a", "â", "a",
		"é", "e", "ê", "e",
		"í", "i",
		"ó", "o", "ô", "o", "õ", "o",
		"ú", "u", "ü", "u",
		"ç", "c",
	)
	return replacer.Replace(n)
}

func ActivityKindOf(name string) ActivityKind {
	n := normalizeActivityName(name)
	if strings.Contains(n, "solido") {
		return KindSolido
	}
	if strings.Contains(n, "liquido") {
		return KindLiquido
	}
	return KindOther
}

// LoadMemberBlocks varre escalas salvas e retorna membros que já fizeram sólido ou líquido.
func LoadMemberBlocks(db *gorm.DB) (MemberBlocks, error) {
	var rows []struct {
		MemberID int
		Name     string
	}

	err := db.Table("scale_items").
		Select("scale_items.member_id, atividades.name").
		Joins("JOIN atividades ON atividades.id = scale_items.atividade_id").
		Scan(&rows).Error
	if err != nil {
		return MemberBlocks{}, err
	}

	blocks := MemberBlocks{
		Solido:  make(map[int]bool),
		Liquido: make(map[int]bool),
	}

	for _, row := range rows {
		switch ActivityKindOf(row.Name) {
		case KindSolido:
			blocks.Solido[row.MemberID] = true
		case KindLiquido:
			blocks.Liquido[row.MemberID] = true
		}
	}

	return blocks, nil
}

func isMemberBlocked(memberID int, atividade schemas.Atividade, blocks MemberBlocks) bool {
	switch ActivityKindOf(atividade.Name) {
	case KindSolido:
		return blocks.Solido[memberID]
	case KindLiquido:
		return blocks.Liquido[memberID]
	default:
		return false
	}
}

// AssignMembers distribui membros às atividades sem repetir sólido/líquido para quem já fez.
func AssignMembers(
	members []schemas.Member,
	atividades []schemas.Atividade,
	blocks MemberBlocks,
) ([]Pair, error) {
	remaining := make([]schemas.Member, len(members))
	copy(remaining, members)
	rand.Shuffle(len(remaining), func(i, j int) {
		remaining[i], remaining[j] = remaining[j], remaining[i]
	})

	result := make([]Pair, len(atividades))

	for i, atividade := range atividades {
		var candidateIndexes []int
		for j, member := range remaining {
			if !isMemberBlocked(member.ID, atividade, blocks) {
				candidateIndexes = append(candidateIndexes, j)
			}
		}

		if len(candidateIndexes) == 0 {
			switch ActivityKindOf(atividade.Name) {
			case KindSolido:
				return nil, fmt.Errorf(
					"não há membros disponíveis para %q: todos os ativos já fizeram sólido em escalas anteriores",
					atividade.Name,
				)
			case KindLiquido:
				return nil, fmt.Errorf(
					"não há membros disponíveis para %q: todos os ativos já fizeram líquido em escalas anteriores",
					atividade.Name,
				)
			default:
				return nil, fmt.Errorf("não há membros disponíveis para %q", atividade.Name)
			}
		}

		pick := candidateIndexes[rand.Intn(len(candidateIndexes))]
		result[i] = Pair{
			Member:    remaining[pick],
			Atividade: atividade,
		}
		remaining = append(remaining[:pick], remaining[pick+1:]...)
	}

	return result, nil
}
