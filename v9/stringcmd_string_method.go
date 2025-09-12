package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringCmdStringMethod struct {
	source *v9src.StringCmd
}

func (h *StringCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *StringCmdStringMethod) GetName() string               { return "string" }
func (h *StringCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringCmdStringMethod) GetIsStatic() bool             { return true }
func (h *StringCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
