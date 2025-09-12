package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringStructMapCmdValMethod struct {
	source *v9src.StringStructMapCmd
}

func (h *StringStructMapCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *StringStructMapCmdValMethod) GetName() string               { return "val" }
func (h *StringStructMapCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringStructMapCmdValMethod) GetIsStatic() bool             { return true }
func (h *StringStructMapCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringStructMapCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringStructMapCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
