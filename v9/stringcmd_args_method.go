package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringCmdArgsMethod struct {
	source *v9src.StringCmd
}

func (h *StringCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *StringCmdArgsMethod) GetName() string               { return "args" }
func (h *StringCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *StringCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
