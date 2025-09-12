package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntSliceCmdNameMethod struct {
	source *v9src.IntSliceCmd
}

func (h *IntSliceCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *IntSliceCmdNameMethod) GetName() string               { return "name" }
func (h *IntSliceCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntSliceCmdNameMethod) GetIsStatic() bool             { return true }
func (h *IntSliceCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntSliceCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntSliceCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
