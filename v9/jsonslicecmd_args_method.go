package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type JSONSliceCmdArgsMethod struct {
	source *v9src.JSONSliceCmd
}

func (h *JSONSliceCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *JSONSliceCmdArgsMethod) GetName() string               { return "args" }
func (h *JSONSliceCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *JSONSliceCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *JSONSliceCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *JSONSliceCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *JSONSliceCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
