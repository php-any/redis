package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type VectorScoreSliceCmdResultMethod struct {
	source *v9src.VectorScoreSliceCmd
}

func (h *VectorScoreSliceCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *VectorScoreSliceCmdResultMethod) GetName() string               { return "result" }
func (h *VectorScoreSliceCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *VectorScoreSliceCmdResultMethod) GetIsStatic() bool             { return true }
func (h *VectorScoreSliceCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *VectorScoreSliceCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *VectorScoreSliceCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
