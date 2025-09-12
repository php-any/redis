package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringStructMapCmdResultMethod struct {
	source *v9src.StringStructMapCmd
}

func (h *StringStructMapCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *StringStructMapCmdResultMethod) GetName() string               { return "result" }
func (h *StringStructMapCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringStructMapCmdResultMethod) GetIsStatic() bool             { return true }
func (h *StringStructMapCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringStructMapCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringStructMapCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
