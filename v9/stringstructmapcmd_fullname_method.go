package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringStructMapCmdFullNameMethod struct {
	source *v9src.StringStructMapCmd
}

func (h *StringStructMapCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *StringStructMapCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *StringStructMapCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringStructMapCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *StringStructMapCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringStructMapCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringStructMapCmdFullNameMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
