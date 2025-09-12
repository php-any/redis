package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FloatSliceCmdResultMethod struct {
	source *v9src.FloatSliceCmd
}

func (h *FloatSliceCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *FloatSliceCmdResultMethod) GetName() string               { return "result" }
func (h *FloatSliceCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FloatSliceCmdResultMethod) GetIsStatic() bool             { return true }
func (h *FloatSliceCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FloatSliceCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FloatSliceCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
