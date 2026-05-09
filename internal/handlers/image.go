package handlers

import (
	"net/http"
	"github.com/Edx0n/unsplash-proxy-api-app/internal/models"
	"github.com/Edx0n/unsplash-proxy-api-app/internal/store"
	"github.com/labstack/echo/v4"
)

func ListImages(c echo.Context) error {
	return c.JSON(http.StatusOK, store.Images)
}

func GetImage(c echo.Context) error {
	id := c.Param("id")
	if img, ok := store.Images[id]; ok {
		return c.JSON(http.StatusOK, img)
	}
	return echo.NewHTTPError(http.StatusNotFound, "Image not found")
}

func CreateImage(c echo.Context) error {
	var img models.Image
	if err := c.Bind(&img); err != nil || img.ID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid input")
	}
	store.Images[img.ID] = img
	return c.JSON(http.StatusCreated, img)
}

func UpdateImage(c echo.Context) error {
	id := c.Param("id")
	var img models.Image
	if err := c.Bind(&img); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid input")
	}
	img.ID = id
	store.Images[id] = img
	return c.JSON(http.StatusOK, img)
}

func DeleteImage(c echo.Context) error {
	delete(store.Images, c.Param("id"))
	return c.NoContent(http.StatusNoContent)
}

func GetStats(c echo.Context) error {
	return c.JSON(http.StatusOK, models.Stats{TotalImages: len(store.Images)})
}