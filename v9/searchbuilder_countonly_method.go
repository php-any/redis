package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderCountOnlyMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderCountOnlyMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.CountOnly()
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderCountOnlyMethod) GetName() string               { return "countOnly" }
func (h *SearchBuilderCountOnlyMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SearchBuilderCountOnlyMethod) GetIsStatic() bool             { return true }
func (h *SearchBuilderCountOnlyMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SearchBuilderCountOnlyMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SearchBuilderCountOnlyMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
