package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type VectorScoreSliceCmdValMethod struct {
	source *v9src.VectorScoreSliceCmd
}

func (h *VectorScoreSliceCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *VectorScoreSliceCmdValMethod) GetName() string               { return "val" }
func (h *VectorScoreSliceCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *VectorScoreSliceCmdValMethod) GetIsStatic() bool             { return true }
func (h *VectorScoreSliceCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *VectorScoreSliceCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *VectorScoreSliceCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
