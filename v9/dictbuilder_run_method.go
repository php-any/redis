package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type DictBuilderRunMethod struct {
	source *v9src.DictBuilder
}

func (h *DictBuilderRunMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Run()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *DictBuilderRunMethod) GetName() string               { return "run" }
func (h *DictBuilderRunMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *DictBuilderRunMethod) GetIsStatic() bool             { return true }
func (h *DictBuilderRunMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *DictBuilderRunMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *DictBuilderRunMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
