package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntPointerSliceCmdNameMethod struct {
	source *v9src.IntPointerSliceCmd
}

func (h *IntPointerSliceCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *IntPointerSliceCmdNameMethod) GetName() string               { return "name" }
func (h *IntPointerSliceCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntPointerSliceCmdNameMethod) GetIsStatic() bool             { return true }
func (h *IntPointerSliceCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntPointerSliceCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntPointerSliceCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
