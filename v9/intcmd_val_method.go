package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntCmdValMethod struct {
	source *v9src.IntCmd
}

func (h *IntCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *IntCmdValMethod) GetName() string               { return "val" }
func (h *IntCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntCmdValMethod) GetIsStatic() bool             { return true }
func (h *IntCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
