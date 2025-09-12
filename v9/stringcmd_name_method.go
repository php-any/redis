package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringCmdNameMethod struct {
	source *v9src.StringCmd
}

func (h *StringCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *StringCmdNameMethod) GetName() string               { return "name" }
func (h *StringCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringCmdNameMethod) GetIsStatic() bool             { return true }
func (h *StringCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
