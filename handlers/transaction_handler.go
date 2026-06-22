package handlers

import (
	"fmt"
	"net/http"
	"tr-bancaria/models"
	"tr-bancaria/services" // Llamado a los archivos de services

	"github.com/gin-gonic/gin"
)

// ===================== Forma dinámica ======================
// Forma de estructura dinámica con vinculación de servicios separados
type TransactionHandler struct {
	// Llama a la estructura necesaria colocada en la carpeta de services
	Service *services.TransactionService
}

func NewTransactionHandler(
	service *services.TransactionService,
) *TransactionHandler {

	return &TransactionHandler{
		Service: service,
	}

}

// Esta función realiza la modulación de los servicios y separa la lógica de negocio
func (h *TransactionHandler) CreateTransaction(c *gin.Context) {

	var input models.Transaction

	// convertir JSON a estructura Go
	if err := c.ShouldBindJSON(&input); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "JSON inválido",
		})

		return
	}

	fmt.Printf("\n📥 [HANDLER] Datos recibidos por POST: %+v\n\n", input)

	err := h.Service.CreateTransaction(&input)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusCreated, gin.H{

		"message": "Transacción creada correctamente",

		"data": input,
	})

}
