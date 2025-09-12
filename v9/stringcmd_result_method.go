package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringCmdResultMethod struct {
	source *v9src.StringCmd
}

func (h *StringCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *StringCmdResultMethod) GetName() string               { return "result" }
func (h *StringCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringCmdResultMethod) GetIsStatic() bool             { return true }
func (h *StringCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
