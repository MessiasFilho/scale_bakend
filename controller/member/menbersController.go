package controller

import (
	"scale_backend/config"
	"scale_backend/helper/scaleassign"
	"scale_backend/schemas"
	"time"

	"github.com/gofiber/fiber/v2"
)

func CreateMember(c *fiber.Ctx) error {
	var member MemberRequest
	if err := c.BodyParser(&member); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	newMember := schemas.Member{
		Name:      member.Name,
		Fone:      member.Fone,
		Status:    "active",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := config.DB.Create(&newMember).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create member",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Member created successfully",
	})
}

func GetMembers(c *fiber.Ctx) error {
	var members []schemas.Member
	if err := config.DB.Find(&members).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get members",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": members,
	})
}

func GetMemberById(c *fiber.Ctx) error {
	id := c.Params("id")
	var member schemas.Member
	if err := config.DB.Where("id = ?", id).First(&member).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get member",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": member,
	})
}

func UpdateMember(c *fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateMemberRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	var member schemas.Member
	if err := config.DB.Where("id = ?", id).First(&member).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get member",
		})
	}

	if err := config.DB.Model(&member).Updates(req).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update member",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Member updated successfully",
	})
}

func DeleteMember(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := config.DB.Where("id = ?", id).Delete(&schemas.Member{}).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete member",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Member deleted successfully",
	})
}

func GenerateListMenber(c *fiber.Ctx) error {

	var members []schemas.Member
	var atividades []schemas.Atividade

	if err := config.DB.Where("status = ?", "active").Find(&members).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get members",
		})
	}
	if err := config.DB.Find(&atividades).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get atividades",
		})
	}

	listSize := len(atividades)
	if listSize == 0 {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"data": []MemberAtividadeItem{},
		})
	}

	if len(members) < listSize {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Not enough active members for the number of activities",
		})
	}

	blocks, err := scaleassign.LoadMemberBlocks(config.DB)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to load scale history",
		})
	}

	pairs, err := scaleassign.AssignMembers(members, atividades, blocks)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	result := make([]MemberAtividadeItem, len(pairs))
	for i, pair := range pairs {
		result[i] = MemberAtividadeItem{
			Member:    pair.Member,
			Atividade: pair.Atividade,
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": result,
	})
}
