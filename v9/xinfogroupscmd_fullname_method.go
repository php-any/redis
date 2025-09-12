package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoGroupsCmdFullNameMethod struct {
	source *v9src.XInfoGroupsCmd
}

func (h *XInfoGroupsCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoGroupsCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *XInfoGroupsCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoGroupsCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *XInfoGroupsCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoGroupsCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoGroupsCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
