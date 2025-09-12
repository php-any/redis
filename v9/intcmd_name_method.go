package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntCmdNameMethod struct {
	source *v9src.IntCmd
}

func (h *IntCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *IntCmdNameMethod) GetName() string               { return "name" }
func (h *IntCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntCmdNameMethod) GetIsStatic() bool             { return true }
func (h *IntCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
