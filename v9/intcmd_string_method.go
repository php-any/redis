package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntCmdStringMethod struct {
	source *v9src.IntCmd
}

func (h *IntCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *IntCmdStringMethod) GetName() string               { return "string" }
func (h *IntCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntCmdStringMethod) GetIsStatic() bool             { return true }
func (h *IntCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
