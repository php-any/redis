package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringStructMapCmdArgsMethod struct {
	source *v9src.StringStructMapCmd
}

func (h *StringStructMapCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *StringStructMapCmdArgsMethod) GetName() string               { return "args" }
func (h *StringStructMapCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringStructMapCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *StringStructMapCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringStructMapCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringStructMapCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
