package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateCmdNameMethod struct {
	source *v9src.AggregateCmd
}

func (h *AggregateCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *AggregateCmdNameMethod) GetName() string               { return "name" }
func (h *AggregateCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *AggregateCmdNameMethod) GetIsStatic() bool             { return true }
func (h *AggregateCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *AggregateCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *AggregateCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
