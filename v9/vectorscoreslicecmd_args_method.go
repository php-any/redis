package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type VectorScoreSliceCmdArgsMethod struct {
	source *v9src.VectorScoreSliceCmd
}

func (h *VectorScoreSliceCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *VectorScoreSliceCmdArgsMethod) GetName() string               { return "args" }
func (h *VectorScoreSliceCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *VectorScoreSliceCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *VectorScoreSliceCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *VectorScoreSliceCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *VectorScoreSliceCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
