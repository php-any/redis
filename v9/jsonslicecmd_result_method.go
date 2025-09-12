package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type JSONSliceCmdResultMethod struct {
	source *v9src.JSONSliceCmd
}

func (h *JSONSliceCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *JSONSliceCmdResultMethod) GetName() string               { return "result" }
func (h *JSONSliceCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *JSONSliceCmdResultMethod) GetIsStatic() bool             { return true }
func (h *JSONSliceCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *JSONSliceCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *JSONSliceCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
