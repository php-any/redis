package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StatusCmdNameMethod struct {
	source *v9src.StatusCmd
}

func (h *StatusCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *StatusCmdNameMethod) GetName() string               { return "name" }
func (h *StatusCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StatusCmdNameMethod) GetIsStatic() bool             { return true }
func (h *StatusCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StatusCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StatusCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
