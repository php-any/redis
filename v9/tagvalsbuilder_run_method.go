package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TagValsBuilderRunMethod struct {
	source *v9src.TagValsBuilder
}

func (h *TagValsBuilderRunMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Run()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *TagValsBuilderRunMethod) GetName() string               { return "run" }
func (h *TagValsBuilderRunMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TagValsBuilderRunMethod) GetIsStatic() bool             { return true }
func (h *TagValsBuilderRunMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TagValsBuilderRunMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TagValsBuilderRunMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
