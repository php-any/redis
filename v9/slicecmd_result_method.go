package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SliceCmdResultMethod struct {
	source *v9src.SliceCmd
}

func (h *SliceCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *SliceCmdResultMethod) GetName() string               { return "result" }
func (h *SliceCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SliceCmdResultMethod) GetIsStatic() bool             { return true }
func (h *SliceCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SliceCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SliceCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
