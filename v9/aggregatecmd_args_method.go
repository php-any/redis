package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateCmdArgsMethod struct {
	source *v9src.AggregateCmd
}

func (h *AggregateCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *AggregateCmdArgsMethod) GetName() string               { return "args" }
func (h *AggregateCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *AggregateCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *AggregateCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *AggregateCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *AggregateCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
