package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SpellCheckBuilderRunMethod struct {
	source *v9src.SpellCheckBuilder
}

func (h *SpellCheckBuilderRunMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Run()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *SpellCheckBuilderRunMethod) GetName() string               { return "run" }
func (h *SpellCheckBuilderRunMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SpellCheckBuilderRunMethod) GetIsStatic() bool             { return true }
func (h *SpellCheckBuilderRunMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SpellCheckBuilderRunMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SpellCheckBuilderRunMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
