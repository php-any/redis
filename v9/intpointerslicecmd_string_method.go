package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntPointerSliceCmdStringMethod struct {
	source *v9src.IntPointerSliceCmd
}

func (h *IntPointerSliceCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *IntPointerSliceCmdStringMethod) GetName() string               { return "string" }
func (h *IntPointerSliceCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntPointerSliceCmdStringMethod) GetIsStatic() bool             { return true }
func (h *IntPointerSliceCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntPointerSliceCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntPointerSliceCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
