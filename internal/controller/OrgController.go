package controller

import (
	"github.com/EmployeeOrgManagement/internal/model"
	"github.com/EmployeeOrgManagement/internal/service"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

type OrgController struct {
	service *service.OrgService
}

func GetOrgController(service *service.OrgService) *OrgController {
	return &OrgController{service: service}
}
func (orgController *OrgController) AddOrg(c *gin.Context) {
	var org model.Organization
	if err := c.ShouldBindJSON(&org); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}
	if err := orgController.service.AddOrg(org); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Organization created successfully",
	})
}
func (orgcontroller *OrgController) DeleteOrg(c *gin.Context) {
	idStr := c.Param("id")

	if idStr == "" {
		c.JSON(400, gin.H{"error": "id is required"})
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid id"})
		return
	}
	if err := orgcontroller.service.DeleteOrg(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": "Organization deleted successfully",
	})
}
func (OrgController *OrgController) GetOrg(c *gin.Context) {
	pagestr := c.DefaultQuery("page", "1")
	sizestr := c.DefaultQuery("size", "10")

	page, _ := strconv.Atoi(pagestr)
	size, _ := strconv.Atoi(sizestr)
	offset := (page - 1) * size

	row, err := OrgController.service.GetOrg(size, offset)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"data": row,
		"page": pagestr,
		"size": sizestr,
	})

}
func (OrgController *OrgController) GetOrgById(c *gin.Context) {
	idStr := c.Param("id")

	if idStr == "" {
		c.JSON(400, gin.H{"error": "id is required"})
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid id"})
		return
	}
	row, err := OrgController.service.GetOrgById(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"data": row,
	})
}
