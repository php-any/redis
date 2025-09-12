package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderNoStopWordsMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderNoStopWordsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.NoStopWords()
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderNoStopWordsMethod) GetName() string               { return "noStopWords" }
func (h *SearchBuilderNoStopWordsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SearchBuilderNoStopWordsMethod) GetIsStatic() bool             { return true }
func (h *SearchBuilderNoStopWordsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SearchBuilderNoStopWordsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SearchBuilderNoStopWordsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
