package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntSliceCmdValMethod struct {
	source *v9src.IntSliceCmd
}

func (h *IntSliceCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *IntSliceCmdValMethod) GetName() string               { return "val" }
func (h *IntSliceCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntSliceCmdValMethod) GetIsStatic() bool             { return true }
func (h *IntSliceCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntSliceCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntSliceCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
