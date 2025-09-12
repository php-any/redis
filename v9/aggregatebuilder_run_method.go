package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type AggregateBuilderRunMethod struct {
	source *v9src.AggregateBuilder
}

func (h *AggregateBuilderRunMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Run()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *AggregateBuilderRunMethod) GetName() string               { return "run" }
func (h *AggregateBuilderRunMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *AggregateBuilderRunMethod) GetIsStatic() bool             { return true }
func (h *AggregateBuilderRunMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *AggregateBuilderRunMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *AggregateBuilderRunMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
