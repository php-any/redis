package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StatusCmdValMethod struct {
	source *v9src.StatusCmd
}

func (h *StatusCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *StatusCmdValMethod) GetName() string               { return "val" }
func (h *StatusCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StatusCmdValMethod) GetIsStatic() bool             { return true }
func (h *StatusCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StatusCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StatusCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
