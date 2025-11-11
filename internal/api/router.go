package api

import (
	_ "aiplus/docs"
	"aiplus/internal/config"
	"aiplus/internal/handler"
	"aiplus/internal/repository"
	"aiplus/internal/service"
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	"gorm.io/gorm"
)

func New(cfg config.Config, database *gorm.DB) (*echo.Echo, error) {
	employeeRepository := repository.New(database)
	employeeService := service.New(employeeRepository)
	employeeHandler := handler.New(*employeeService)

	timeoutWithConfig := echoMiddleware.TimeoutWithConfig(
		echoMiddleware.TimeoutConfig{
			Skipper:      echoMiddleware.DefaultSkipper,
			ErrorMessage: "timeout error",
			Timeout:      cfg.Timeout,
		})

	e := echo.New()
	e.HideBanner = true
	e.Debug = true
	e.Use(echoMiddleware.Recover(), timeoutWithConfig)

	e.GET("/swagger/*", echoSwagger.WrapHandler)

	e.POST("/api/employees", employeeHandler.Create)
	e.GET("/api/employees", employeeHandler.GetList)
	e.GET("/api/employees/:employeeID", employeeHandler.GetByID)
	e.DELETE("/api/employees/:employeeID", employeeHandler.Delete)
	e.PUT("/api/employees/:employeeID", employeeHandler.Update)

	return e, nil
}
