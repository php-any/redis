package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZSliceCmdResultMethod struct {
	source *v9src.ZSliceCmd
}

func (h *ZSliceCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *ZSliceCmdResultMethod) GetName() string               { return "result" }
func (h *ZSliceCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZSliceCmdResultMethod) GetIsStatic() bool             { return true }
func (h *ZSliceCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZSliceCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZSliceCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
