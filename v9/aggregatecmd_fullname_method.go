package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateCmdFullNameMethod struct {
	source *v9src.AggregateCmd
}

func (h *AggregateCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *AggregateCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *AggregateCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *AggregateCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *AggregateCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *AggregateCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *AggregateCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
