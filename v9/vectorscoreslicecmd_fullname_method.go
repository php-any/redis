package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type VectorScoreSliceCmdFullNameMethod struct {
	source *v9src.VectorScoreSliceCmd
}

func (h *VectorScoreSliceCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *VectorScoreSliceCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *VectorScoreSliceCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *VectorScoreSliceCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *VectorScoreSliceCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *VectorScoreSliceCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *VectorScoreSliceCmdFullNameMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
