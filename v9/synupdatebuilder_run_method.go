package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SynUpdateBuilderRunMethod struct {
	source *v9src.SynUpdateBuilder
}

func (h *SynUpdateBuilderRunMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Run()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *SynUpdateBuilderRunMethod) GetName() string               { return "run" }
func (h *SynUpdateBuilderRunMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SynUpdateBuilderRunMethod) GetIsStatic() bool             { return true }
func (h *SynUpdateBuilderRunMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SynUpdateBuilderRunMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SynUpdateBuilderRunMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
