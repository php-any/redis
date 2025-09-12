package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntPointerSliceCmdArgsMethod struct {
	source *v9src.IntPointerSliceCmd
}

func (h *IntPointerSliceCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *IntPointerSliceCmdArgsMethod) GetName() string               { return "args" }
func (h *IntPointerSliceCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntPointerSliceCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *IntPointerSliceCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntPointerSliceCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntPointerSliceCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
