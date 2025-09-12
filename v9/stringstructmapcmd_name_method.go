package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringStructMapCmdNameMethod struct {
	source *v9src.StringStructMapCmd
}

func (h *StringStructMapCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *StringStructMapCmdNameMethod) GetName() string               { return "name" }
func (h *StringStructMapCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringStructMapCmdNameMethod) GetIsStatic() bool             { return true }
func (h *StringStructMapCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringStructMapCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringStructMapCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
