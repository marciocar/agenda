package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// contextKeyInternalUser é a chave usada para armazenar o ID do usuário interno
// no contexto da requisição.
const contextKeyInternalUser = "internal_user_id"

// InternalAuthMiddleware é um stub de autenticação interna (SACOLA-41, opção A).
// Aceita o header X-Internal-User contendo o UUID do usuário interno.
// Exportado para permitir reuso em testes de handler.
//
// TODO(SACOLA-XX): substituir pela integração real com o auth interno da
// plataforma MagenPay (validação de sessão/token).
func InternalAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.GetHeader("X-Internal-User")
		if raw == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    "unauthorized",
					"message": "header X-Internal-User é obrigatório",
				},
			})
			return
		}

		userID, err := uuid.Parse(raw)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    "unauthorized",
					"message": "X-Internal-User deve ser um UUID válido",
				},
			})
			return
		}

		c.Set(contextKeyInternalUser, userID)
		c.Next()
	}
}

// internalUserFromContext recupera o ID do usuário interno autenticado.
func internalUserFromContext(c *gin.Context) (uuid.UUID, bool) {
	v, ok := c.Get(contextKeyInternalUser)
	if !ok {
		return uuid.Nil, false
	}
	id, ok := v.(uuid.UUID)
	return id, ok
}
