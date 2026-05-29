package domain

import "errors"

// Erros de domínio compartilhados entre as camadas service e repository.
// Handlers traduzem esses erros para os status HTTP apropriados.
var (
	// ErrNotFound indica que a entidade solicitada não existe.
	ErrNotFound = errors.New("recurso não encontrado")

	// ErrValidation indica entrada inválida segundo as regras de negócio.
	ErrValidation = errors.New("dados inválidos")

	// ErrConflict indica violação de unicidade ou estado conflitante.
	ErrConflict = errors.New("conflito de estado")
)
