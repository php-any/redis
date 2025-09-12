package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type VectorScoreSliceCmdNameMethod struct {
	source *v9src.VectorScoreSliceCmd
}

func (h *VectorScoreSliceCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *VectorScoreSliceCmdNameMethod) GetName() string               { return "name" }
func (h *VectorScoreSliceCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *VectorScoreSliceCmdNameMethod) GetIsStatic() bool             { return true }
func (h *VectorScoreSliceCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *VectorScoreSliceCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *VectorScoreSliceCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
