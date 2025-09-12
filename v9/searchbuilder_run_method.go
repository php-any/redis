package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderRunMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderRunMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Run()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *SearchBuilderRunMethod) GetName() string               { return "run" }
func (h *SearchBuilderRunMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SearchBuilderRunMethod) GetIsStatic() bool             { return true }
func (h *SearchBuilderRunMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SearchBuilderRunMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SearchBuilderRunMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
