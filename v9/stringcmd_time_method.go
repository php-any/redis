package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringCmdTimeMethod struct {
	source *v9src.StringCmd
}

func (h *StringCmdTimeMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Time()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *StringCmdTimeMethod) GetName() string               { return "time" }
func (h *StringCmdTimeMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringCmdTimeMethod) GetIsStatic() bool             { return true }
func (h *StringCmdTimeMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringCmdTimeMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringCmdTimeMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
