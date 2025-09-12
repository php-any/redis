package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoGroupsCmdValMethod struct {
	source *v9src.XInfoGroupsCmd
}

func (h *XInfoGroupsCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoGroupsCmdValMethod) GetName() string               { return "val" }
func (h *XInfoGroupsCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoGroupsCmdValMethod) GetIsStatic() bool             { return true }
func (h *XInfoGroupsCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoGroupsCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoGroupsCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
