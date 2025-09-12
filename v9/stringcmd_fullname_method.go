package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringCmdFullNameMethod struct {
	source *v9src.StringCmd
}

func (h *StringCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *StringCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *StringCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *StringCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
