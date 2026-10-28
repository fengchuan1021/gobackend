package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetAppRunCountByAscending(c *gin.Context) {
	type AppInfo struct {
		PackageName   string `json:"packageName"`
		LabelName     string `json:"labelName"`
		InstallTime   int    `json:"installTime"`
		InstallSource string `json:"installSource"`
	}
	var appList []AppInfo
	err := c.ShouldBindJSON(&appList)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, appList)
}
