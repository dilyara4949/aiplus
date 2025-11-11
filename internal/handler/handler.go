package handler

import (
	"aiplus/internal/model"
	"aiplus/internal/service"
	"github.com/labstack/echo/v4"
	"net/http"
)

type Handler struct {
	service service.Employee
}

func New(service service.Employee) *Handler {
	return &Handler{
		service: service,
	}
}

// Create
// @Summary Create a new employee
// @Description Creates a new employee record in the database
// @Tags employees
// @Accept json
// @Produce json
// @Param employee body model.CreateEmployeeRequest true "Employee data"
// @Success 200 {object} model.Employee
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/employees [post]
func (h *Handler) Create(c echo.Context) error {
	var req model.CreateEmployeeRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	if validRequest := req.Validate(); validRequest != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": validRequest.Error()})
	}

	employee, err := h.service.Create(c.Request().Context(), req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, employee)
}

// GetByID
// @Summary Get by id employee
// @Description Get by id employee
// @Tags employees
// @Accept json
// @Produce json
// @Param employeeID path string true "Employees ID"
// @Success 200 {object} model.Employee
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/employees/{employeeID} [get]
func (h *Handler) GetByID(c echo.Context) error {
	employeeID := c.Param("employeeID")

	employee, err := h.service.GetByID(c.Request().Context(), employeeID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, employee)
}

// GetList
// @Summary      Get list of employees
// @Description  Returns a paginated list of employees
// @Tags         employees
// @Accept       json
// @Produce      json
// @Param        page      query     int  false  "Page number (default 1)"
// @Param        pageSize  query     int  false  "Number of items per page (default 30)"
// @Success      200       {array}   model.Employee
// @Failure      500       {object}  map[string]string
// @Router       /api/employees [get]
func (h *Handler) GetList(c echo.Context) error {
	page, pageSize := GetPageInfo(c)

	employees, err := h.service.GetList(c.Request().Context(), page, pageSize)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, employees)
}

// Delete
// @Summary      Delete employee by ID
// @Description  Deletes employee from the database by its UUID
// @Tags         employees
// @Param        employeeID   path      string  true  "employee UUID"
// @Success      200  {string}  string  "employee deleted successfully"
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /api/employees/{employeeID} [delete]
func (h *Handler) Delete(c echo.Context) error {
	employeeID := c.Param("employeeID")

	err := h.service.Delete(c.Request().Context(), employeeID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, "employee deleted")
}

// Update
// @Summary Update employee
// @Description Update an existing employee by its ID
// @Tags employees
// @Accept json
// @Produce json
// @Param employeeID path string true "employee ID"
// @Param requestBody body model.UpdateEmployeeRequest true "Update Employee Request Body"
// @Success 200 {object} model.Employee "employee updated successfully"
// @Failure 400 {object} string "Bad Request"
// @Failure 500 {object} string "Internal Server Error"
// @Router /api/employees/{employeeID} [put]
func (h *Handler) Update(c echo.Context) error {
	employeeID := c.Param("employeeID")

	var request model.UpdateEmployeeRequest
	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	employee, err := h.service.Update(c.Request().Context(), request, employeeID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, employee)
}
