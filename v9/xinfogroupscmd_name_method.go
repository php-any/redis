package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoGroupsCmdNameMethod struct {
	source *v9src.XInfoGroupsCmd
}

func (h *XInfoGroupsCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoGroupsCmdNameMethod) GetName() string               { return "name" }
func (h *XInfoGroupsCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoGroupsCmdNameMethod) GetIsStatic() bool             { return true }
func (h *XInfoGroupsCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoGroupsCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoGroupsCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
