package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringSliceCmdResultMethod struct {
	source *v9src.StringSliceCmd
}

func (h *StringSliceCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *StringSliceCmdResultMethod) GetName() string               { return "result" }
func (h *StringSliceCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringSliceCmdResultMethod) GetIsStatic() bool             { return true }
func (h *StringSliceCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringSliceCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringSliceCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
