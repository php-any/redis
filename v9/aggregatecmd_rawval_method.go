package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateCmdRawValMethod struct {
	source *v9src.AggregateCmd
}

func (h *AggregateCmdRawValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.RawVal()
	return data.NewAnyValue(ret0), nil
}

func (h *AggregateCmdRawValMethod) GetName() string               { return "rawVal" }
func (h *AggregateCmdRawValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *AggregateCmdRawValMethod) GetIsStatic() bool             { return true }
func (h *AggregateCmdRawValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *AggregateCmdRawValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *AggregateCmdRawValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
