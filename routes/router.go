package routes

import (
	"os"

	atividadeController "scale_backend/controller/atividade"
	controller "scale_backend/controller/member"
	scaleController "scale_backend/controller/scale"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func Init() {

	app := fiber.New(fiber.Config{
		AppName: "Scale Backend",
	})

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	app.Post("/members", controller.CreateMember)
	app.Get("/members", controller.GetMembers)
	app.Get("/members/generate-list-menber", controller.GenerateListMenber)
	app.Get("/scale-lists", scaleController.GetScaleLists)
	app.Post("/scale-lists", scaleController.SaveScaleList)
	app.Get("/scale-lists/:id", scaleController.GetScaleListById)
	app.Delete("/scale-lists/:id", scaleController.DeleteScaleList)
	app.Get("/members/:id", controller.GetMemberById)
	app.Put("/members/:id", controller.UpdateMember)
	app.Delete("/members/:id", controller.DeleteMember)

	app.Post("/atividades", atividadeController.CreateAtividade)
	app.Get("/atividades", atividadeController.GetAtividades)
	app.Get("/atividades/:id", atividadeController.GetAtividadeById)
	app.Put("/atividades/:id", atividadeController.UpdateAtividade)
	app.Delete("/atividades/:id", atividadeController.DeleteAtividade)

	port := os.Getenv("PORT")
	if port == "" {
		port = "4044"
	}
	app.Listen(":" + port)
}
