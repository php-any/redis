package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateCmdResultMethod struct {
	source *v9src.AggregateCmd
}

func (h *AggregateCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *AggregateCmdResultMethod) GetName() string               { return "result" }
func (h *AggregateCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *AggregateCmdResultMethod) GetIsStatic() bool             { return true }
func (h *AggregateCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *AggregateCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *AggregateCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
