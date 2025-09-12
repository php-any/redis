package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XStreamSliceCmdResultMethod struct {
	source *v9src.XStreamSliceCmd
}

func (h *XStreamSliceCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *XStreamSliceCmdResultMethod) GetName() string               { return "result" }
func (h *XStreamSliceCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XStreamSliceCmdResultMethod) GetIsStatic() bool             { return true }
func (h *XStreamSliceCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XStreamSliceCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XStreamSliceCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
