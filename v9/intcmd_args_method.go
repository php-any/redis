package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntCmdArgsMethod struct {
	source *v9src.IntCmd
}

func (h *IntCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *IntCmdArgsMethod) GetName() string               { return "args" }
func (h *IntCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *IntCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
