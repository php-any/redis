package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderWithSortByCountMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderWithSortByCountMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.WithSortByCount()
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderWithSortByCountMethod) GetName() string               { return "withSortByCount" }
func (h *SearchBuilderWithSortByCountMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SearchBuilderWithSortByCountMethod) GetIsStatic() bool             { return true }
func (h *SearchBuilderWithSortByCountMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SearchBuilderWithSortByCountMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SearchBuilderWithSortByCountMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
