package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

func main() {
	app := fiber.New()

	app.Post("/tools/pdf/unlock", unlockPDF)

	log.Println("Server starting on :3000")
	log.Fatal(app.Listen(":3000"))
}

func unlockPDF(c *fiber.Ctx) error {
	// Get the uploaded PDF file
	file, err := c.FormFile("pdf")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "PDF file is required",
		})
	}

	// Get the password
	password := c.FormValue("password")
	if password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Password is required",
		})
	}

	// Create temporary directory for processing
	tempDir, err := os.MkdirTemp("", "pdfunlock-*")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create temporary directory",
		})
	}
	defer os.RemoveAll(tempDir)

	// Save uploaded file to temp directory
	inputPath := filepath.Join(tempDir, "input.pdf")
	if err := c.SaveFile(file, inputPath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save uploaded file",
		})
	}

	// Set output path
	outputPath := filepath.Join(tempDir, "output.pdf")

	// Create configuration with password
	conf := model.NewDefaultConfiguration()
	conf.UserPW = password
	conf.OwnerPW = password

	// Decrypt the PDF
	if err := api.DecryptFile(inputPath, outputPath, conf); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to unlock PDF: %v", err),
		})
	}

	// Send the unlocked PDF back to the client
	return c.Download(outputPath, "unlocked.pdf")
}
