package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type AliasBuilderRunMethod struct {
	source *v9src.AliasBuilder
}

func (h *AliasBuilderRunMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Run()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *AliasBuilderRunMethod) GetName() string               { return "run" }
func (h *AliasBuilderRunMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *AliasBuilderRunMethod) GetIsStatic() bool             { return true }
func (h *AliasBuilderRunMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *AliasBuilderRunMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *AliasBuilderRunMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
