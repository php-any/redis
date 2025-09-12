package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntSliceCmdStringMethod struct {
	source *v9src.IntSliceCmd
}

func (h *IntSliceCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *IntSliceCmdStringMethod) GetName() string               { return "string" }
func (h *IntSliceCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntSliceCmdStringMethod) GetIsStatic() bool             { return true }
func (h *IntSliceCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntSliceCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntSliceCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
