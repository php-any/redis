package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StatusCmdErrMethod struct {
	source *v9src.StatusCmd
}

func (h *StatusCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *StatusCmdErrMethod) GetName() string               { return "err" }
func (h *StatusCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StatusCmdErrMethod) GetIsStatic() bool             { return true }
func (h *StatusCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StatusCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StatusCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
