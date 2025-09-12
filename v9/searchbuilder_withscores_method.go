package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderWithScoresMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderWithScoresMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.WithScores()
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderWithScoresMethod) GetName() string               { return "withScores" }
func (h *SearchBuilderWithScoresMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SearchBuilderWithScoresMethod) GetIsStatic() bool             { return true }
func (h *SearchBuilderWithScoresMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SearchBuilderWithScoresMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SearchBuilderWithScoresMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
