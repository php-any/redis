package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateCmdStringMethod struct {
	source *v9src.AggregateCmd
}

func (h *AggregateCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *AggregateCmdStringMethod) GetName() string               { return "string" }
func (h *AggregateCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *AggregateCmdStringMethod) GetIsStatic() bool             { return true }
func (h *AggregateCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *AggregateCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *AggregateCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
