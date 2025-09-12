package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BoolSliceCmdResultMethod struct {
	source *v9src.BoolSliceCmd
}

func (h *BoolSliceCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *BoolSliceCmdResultMethod) GetName() string               { return "result" }
func (h *BoolSliceCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BoolSliceCmdResultMethod) GetIsStatic() bool             { return true }
func (h *BoolSliceCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BoolSliceCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BoolSliceCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
