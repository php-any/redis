package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateCmdRawResultMethod struct {
	source *v9src.AggregateCmd
}

func (h *AggregateCmdRawResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.RawResult()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *AggregateCmdRawResultMethod) GetName() string               { return "rawResult" }
func (h *AggregateCmdRawResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *AggregateCmdRawResultMethod) GetIsStatic() bool             { return true }
func (h *AggregateCmdRawResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *AggregateCmdRawResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *AggregateCmdRawResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
