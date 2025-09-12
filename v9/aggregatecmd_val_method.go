package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateCmdValMethod struct {
	source *v9src.AggregateCmd
}

func (h *AggregateCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewClassValue(NewFTAggregateResultClassFrom(ret0), ctx), nil
}

func (h *AggregateCmdValMethod) GetName() string               { return "val" }
func (h *AggregateCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *AggregateCmdValMethod) GetIsStatic() bool             { return true }
func (h *AggregateCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *AggregateCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *AggregateCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
