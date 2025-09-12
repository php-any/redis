package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ExplainBuilderRunMethod struct {
	source *v9src.ExplainBuilder
}

func (h *ExplainBuilderRunMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Run()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *ExplainBuilderRunMethod) GetName() string               { return "run" }
func (h *ExplainBuilderRunMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ExplainBuilderRunMethod) GetIsStatic() bool             { return true }
func (h *ExplainBuilderRunMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ExplainBuilderRunMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ExplainBuilderRunMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
