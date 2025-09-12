package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionStatsCmdArgsMethod struct {
	source *v9src.FunctionStatsCmd
}

func (h *FunctionStatsCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *FunctionStatsCmdArgsMethod) GetName() string               { return "args" }
func (h *FunctionStatsCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FunctionStatsCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *FunctionStatsCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FunctionStatsCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FunctionStatsCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
