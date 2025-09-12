package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringCmdBoolMethod struct {
	source *v9src.StringCmd
}

func (h *StringCmdBoolMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Bool()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *StringCmdBoolMethod) GetName() string               { return "bool" }
func (h *StringCmdBoolMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringCmdBoolMethod) GetIsStatic() bool             { return true }
func (h *StringCmdBoolMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringCmdBoolMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringCmdBoolMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
