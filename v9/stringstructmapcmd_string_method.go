package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringStructMapCmdStringMethod struct {
	source *v9src.StringStructMapCmd
}

func (h *StringStructMapCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *StringStructMapCmdStringMethod) GetName() string               { return "string" }
func (h *StringStructMapCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringStructMapCmdStringMethod) GetIsStatic() bool             { return true }
func (h *StringStructMapCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringStructMapCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringStructMapCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
