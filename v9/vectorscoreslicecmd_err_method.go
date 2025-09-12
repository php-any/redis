package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type VectorScoreSliceCmdErrMethod struct {
	source *v9src.VectorScoreSliceCmd
}

func (h *VectorScoreSliceCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *VectorScoreSliceCmdErrMethod) GetName() string               { return "err" }
func (h *VectorScoreSliceCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *VectorScoreSliceCmdErrMethod) GetIsStatic() bool             { return true }
func (h *VectorScoreSliceCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *VectorScoreSliceCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *VectorScoreSliceCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
