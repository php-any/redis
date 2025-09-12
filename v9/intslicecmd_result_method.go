package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntSliceCmdResultMethod struct {
	source *v9src.IntSliceCmd
}

func (h *IntSliceCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *IntSliceCmdResultMethod) GetName() string               { return "result" }
func (h *IntSliceCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntSliceCmdResultMethod) GetIsStatic() bool             { return true }
func (h *IntSliceCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntSliceCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntSliceCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
