package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"tr-bancaria/services"
)

type TransactionQueryHandler struct {
	Service *services.TransactionQueryService
}

func NewTransactionQueryHandler(
	service *services.TransactionQueryService,
) *TransactionQueryHandler {

	return &TransactionQueryHandler{
		Service: service,
	}

}

func (h *TransactionQueryHandler) GetTransactions(
	c *gin.Context,
) {

	from := c.Query("from")

	to := c.Query("to")

	data, err := h.Service.GetTransactions(
		from,
		to,
	)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(
		http.StatusOK,
		data,
	)

}
