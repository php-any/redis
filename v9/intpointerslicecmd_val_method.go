package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntPointerSliceCmdValMethod struct {
	source *v9src.IntPointerSliceCmd
}

func (h *IntPointerSliceCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *IntPointerSliceCmdValMethod) GetName() string               { return "val" }
func (h *IntPointerSliceCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntPointerSliceCmdValMethod) GetIsStatic() bool             { return true }
func (h *IntPointerSliceCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntPointerSliceCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntPointerSliceCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
