package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringSliceCmdArgsMethod struct {
	source *v9src.StringSliceCmd
}

func (h *StringSliceCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *StringSliceCmdArgsMethod) GetName() string               { return "args" }
func (h *StringSliceCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringSliceCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *StringSliceCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringSliceCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringSliceCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
