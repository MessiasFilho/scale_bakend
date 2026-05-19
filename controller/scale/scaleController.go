package controller

import (
	"scale_backend/config"
	"scale_backend/schemas"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func SaveScaleList(c *fiber.Ctx) error {
	var req SaveScaleRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if len(req.Items) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Scale items are required",
		})
	}

	now := time.Now()
	scaleList := schemas.ScaleList{
		CreatedAt: now,
		UpdatedAt: now,
	}

	scaleItems := make([]schemas.ScaleItem, len(req.Items))
	for i, item := range req.Items {
		scaleItems[i] = schemas.ScaleItem{
			MemberID:    item.MemberID,
			AtividadeID: item.AtividadeID,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
	}

	tx := config.DB.Begin()
	if err := tx.Create(&scaleList).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save scale list",
		})
	}

	for i := range scaleItems {
		scaleItems[i].ScaleListID = scaleList.ID
	}

	if err := tx.Create(&scaleItems).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save scale items",
		})
	}

	if err := tx.Commit().Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save scale list",
		})
	}

	if err := config.DB.Preload("Member").Preload("Atividade").
		Where("scale_list_id = ?", scaleList.ID).
		Find(&scaleItems).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to load saved scale",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":  "Scale saved successfully",
		"scale_id": scaleList.ID,
		"data":     scaleItems,
	})
}

func GetScaleLists(c *fiber.Ctx) error {
	var lists []schemas.ScaleList
	if err := config.DB.
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Preload("Member").Preload("Atividade")
		}).
		Order("created_at desc").
		Find(&lists).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get scale lists",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": lists,
	})
}

func GetScaleListById(c *fiber.Ctx) error {
	id := c.Params("id")
	var scaleList schemas.ScaleList

	if err := config.DB.
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Preload("Member").Preload("Atividade")
		}).
		First(&scaleList, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Scale not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": scaleList,
	})
}

func DeleteScaleList(c *fiber.Ctx) error {
	id := c.Params("id")

	tx := config.DB.Begin()

	if err := tx.Where("scale_list_id = ?", id).Delete(&schemas.ScaleItem{}).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete scale items",
		})
	}

	if err := tx.Delete(&schemas.ScaleList{}, id).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete scale list",
		})
	}

	if err := tx.Commit().Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete scale list",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Scale deleted successfully",
	})
}
