package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntPointerSliceCmdResultMethod struct {
	source *v9src.IntPointerSliceCmd
}

func (h *IntPointerSliceCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *IntPointerSliceCmdResultMethod) GetName() string               { return "result" }
func (h *IntPointerSliceCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntPointerSliceCmdResultMethod) GetIsStatic() bool             { return true }
func (h *IntPointerSliceCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntPointerSliceCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntPointerSliceCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
