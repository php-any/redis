package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntSliceCmdArgsMethod struct {
	source *v9src.IntSliceCmd
}

func (h *IntSliceCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *IntSliceCmdArgsMethod) GetName() string               { return "args" }
func (h *IntSliceCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntSliceCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *IntSliceCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntSliceCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntSliceCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
