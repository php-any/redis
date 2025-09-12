package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type JSONCmdResultMethod struct {
	source *v9src.JSONCmd
}

func (h *JSONCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *JSONCmdResultMethod) GetName() string               { return "result" }
func (h *JSONCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *JSONCmdResultMethod) GetIsStatic() bool             { return true }
func (h *JSONCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *JSONCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *JSONCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
