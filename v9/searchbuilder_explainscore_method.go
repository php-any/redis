package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderExplainScoreMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderExplainScoreMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.ExplainScore()
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderExplainScoreMethod) GetName() string               { return "explainScore" }
func (h *SearchBuilderExplainScoreMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SearchBuilderExplainScoreMethod) GetIsStatic() bool             { return true }
func (h *SearchBuilderExplainScoreMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SearchBuilderExplainScoreMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SearchBuilderExplainScoreMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
