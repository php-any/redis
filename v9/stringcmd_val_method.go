package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringCmdValMethod struct {
	source *v9src.StringCmd
}

func (h *StringCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *StringCmdValMethod) GetName() string               { return "val" }
func (h *StringCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringCmdValMethod) GetIsStatic() bool             { return true }
func (h *StringCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
