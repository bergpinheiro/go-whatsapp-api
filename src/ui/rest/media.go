package rest

import (
	"os"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/infrastructure/media"
	"github.com/gofiber/fiber/v2"
)

type Media struct{}

func InitRestMedia(app fiber.Router) Media {
	handler := Media{}
	app.Get("/media/s/:token", handler.ServeSignedMedia)
	return handler
}

func (Media) ServeSignedMedia(c *fiber.Ctx) error {
	path, err := media.VerifyDownloadToken(c.Params("token"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString("not found")
	}
	if _, err := os.Stat(path); err != nil {
		return c.Status(fiber.StatusNotFound).SendString("not found")
	}
	return c.SendFile(path)
}
