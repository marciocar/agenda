package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/marciocar/agenda/internal/domain"
)

// errorBody é o envelope padronizado de erro da API.
type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// respondError mapeia erros de domínio para os status HTTP apropriados e
// escreve o envelope de erro padronizado.
func respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": errorBody{
			Code:    "not_found",
			Message: "recurso não encontrado",
		}})
	case errors.Is(err, domain.ErrValidation):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": errorBody{
			Code:    "validation_error",
			Message: "dados inválidos",
			Details: err.Error(),
		}})
	case errors.Is(err, domain.ErrConflict):
		c.JSON(http.StatusConflict, gin.H{"error": errorBody{
			Code:    "conflict",
			Message: "conflito de estado",
			Details: err.Error(),
		}})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": errorBody{
			Code:    "internal_error",
			Message: "erro interno do servidor",
		}})
	}
}

// respondValidation escreve um erro 422 a partir de uma falha de binding/validação.
func respondValidation(c *gin.Context, err error) {
	c.JSON(http.StatusUnprocessableEntity, gin.H{"error": errorBody{
		Code:    "validation_error",
		Message: "corpo da requisição inválido",
		Details: err.Error(),
	}})
}
