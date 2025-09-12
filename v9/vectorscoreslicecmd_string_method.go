package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type VectorScoreSliceCmdStringMethod struct {
	source *v9src.VectorScoreSliceCmd
}

func (h *VectorScoreSliceCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *VectorScoreSliceCmdStringMethod) GetName() string               { return "string" }
func (h *VectorScoreSliceCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *VectorScoreSliceCmdStringMethod) GetIsStatic() bool             { return true }
func (h *VectorScoreSliceCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *VectorScoreSliceCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *VectorScoreSliceCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
