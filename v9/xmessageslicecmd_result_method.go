package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XMessageSliceCmdResultMethod struct {
	source *v9src.XMessageSliceCmd
}

func (h *XMessageSliceCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *XMessageSliceCmdResultMethod) GetName() string               { return "result" }
func (h *XMessageSliceCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XMessageSliceCmdResultMethod) GetIsStatic() bool             { return true }
func (h *XMessageSliceCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XMessageSliceCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XMessageSliceCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
