package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringCmdIntMethod struct {
	source *v9src.StringCmd
}

func (h *StringCmdIntMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Int()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *StringCmdIntMethod) GetName() string               { return "int" }
func (h *StringCmdIntMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringCmdIntMethod) GetIsStatic() bool             { return true }
func (h *StringCmdIntMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringCmdIntMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringCmdIntMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
