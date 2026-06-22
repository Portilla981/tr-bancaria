package handlers

import (
	"net/http"
	"net/http/httptest"

	// "strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGetTransactions(t *testing.T) {

	gin.SetMode(gin.TestMode)

	router := gin.Default()

	// Ruta de prueba GET
	router.GET("/transactions", func(c *gin.Context) {

		c.JSON(
			http.StatusOK,
			gin.H{
				"message": "lista de transacciones",
			},
		)

	})

	request := httptest.NewRequest(
		"GET",
		"/transactions",
		nil,
	)

	response := httptest.NewRecorder()

	router.ServeHTTP(
		response,
		request,
	)

	if response.Code != http.StatusOK {

		t.Errorf(
			"se esperaba 200 pero llego %d",
			response.Code,
		)

	}
}
