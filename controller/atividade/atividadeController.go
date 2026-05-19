package controller

import (
	"scale_backend/config"
	"scale_backend/helper/scaleassign"
	"scale_backend/schemas"
	"time"

	"github.com/gofiber/fiber/v2"
)

func CreateAtividade(c *fiber.Ctx) error {
	var req AtividadeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	newAtividade := schemas.Atividade{
		Name:      req.Name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := config.DB.Create(&newAtividade).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create atividade",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Atividade created successfully",
		"data":    newAtividade,
	})
}

func GetAtividades(c *fiber.Ctx) error {
	var atividades []schemas.Atividade
	if err := config.DB.Find(&atividades).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get atividades",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": atividades,
	})
}

func GetAtividadeById(c *fiber.Ctx) error {
	id := c.Params("id")
	var atividade schemas.Atividade
	if err := config.DB.Where("id = ?", id).First(&atividade).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get atividade",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": atividade,
	})
}

func UpdateAtividade(c *fiber.Ctx) error {
	id := c.Params("id")
	var req AtividadeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}
	var atividade schemas.Atividade

	if err := config.DB.Where("id = ?", id).First(&atividade).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get atividade",
		})
	}

	if err := config.DB.Model(&atividade).Updates(req).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update atividade",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Atividade updated successfully",
	})

}

func DeleteAtividade(c *fiber.Ctx) error {
	id := c.Params("id")
	var atividade schemas.Atividade
	if err := config.DB.Where("id = ?", id).First(&atividade).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Atividade not found",
		})
	}

	switch scaleassign.ActivityKindOf(atividade.Name) {
	case scaleassign.KindLiquido:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Atividade liquido não pode ser deletada",
		})
	case scaleassign.KindSolido:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Atividade solido não pode ser deletada",
		})
	}

	if err := config.DB.Where("id = ?", id).Delete(&schemas.Atividade{}).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete atividade",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Atividade deleted successfully",
	})
}
