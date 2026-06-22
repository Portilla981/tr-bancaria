// Archivo de prueba o test propio de la api automática
package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCreateTransaction(t *testing.T) {

	gin.SetMode(gin.TestMode)

	router := gin.Default()

	// Ruta de prueba
	router.POST("/transactions", func(c *gin.Context) {

		var body map[string]any

		c.BindJSON(&body)

		if body["amount"].(float64) <= 0 {

			c.JSON(
				http.StatusBadRequest,
				gin.H{
					"error": "monto invalido",
				},
			)

			return
		}

		c.JSON(
			http.StatusCreated,
			gin.H{
				"message": "creada",
			},
		)

	})

	requestBody := `{
		"account_id":1,
		"amount":1000,
		"currency":"COP",
		"type":"withdrawal"
	}`

	request := httptest.NewRequest(
		"POST",
		"/transactions",
		strings.NewReader(requestBody),
	)

	request.Header.Set(
		"Content-Type",
		"application/json",
	)

	response := httptest.NewRecorder()

	router.ServeHTTP(
		response,
		request,
	)

	if response.Code != http.StatusCreated {

		t.Errorf(
			"se esperaba 201 pero llego %d",
			response.Code,
		)

	}

}
