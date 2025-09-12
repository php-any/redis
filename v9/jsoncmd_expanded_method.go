package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type JSONCmdExpandedMethod struct {
	source *v9src.JSONCmd
}

func (h *JSONCmdExpandedMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Expanded()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *JSONCmdExpandedMethod) GetName() string               { return "expanded" }
func (h *JSONCmdExpandedMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *JSONCmdExpandedMethod) GetIsStatic() bool             { return true }
func (h *JSONCmdExpandedMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *JSONCmdExpandedMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *JSONCmdExpandedMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
