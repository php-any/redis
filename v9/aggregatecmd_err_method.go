package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateCmdErrMethod struct {
	source *v9src.AggregateCmd
}

func (h *AggregateCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *AggregateCmdErrMethod) GetName() string               { return "err" }
func (h *AggregateCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *AggregateCmdErrMethod) GetIsStatic() bool             { return true }
func (h *AggregateCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *AggregateCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *AggregateCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
