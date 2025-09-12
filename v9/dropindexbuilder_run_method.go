package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type DropIndexBuilderRunMethod struct {
	source *v9src.DropIndexBuilder
}

func (h *DropIndexBuilderRunMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Run()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *DropIndexBuilderRunMethod) GetName() string               { return "run" }
func (h *DropIndexBuilderRunMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *DropIndexBuilderRunMethod) GetIsStatic() bool             { return true }
func (h *DropIndexBuilderRunMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *DropIndexBuilderRunMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *DropIndexBuilderRunMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
