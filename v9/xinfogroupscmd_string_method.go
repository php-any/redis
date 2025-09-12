package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoGroupsCmdStringMethod struct {
	source *v9src.XInfoGroupsCmd
}

func (h *XInfoGroupsCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoGroupsCmdStringMethod) GetName() string               { return "string" }
func (h *XInfoGroupsCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoGroupsCmdStringMethod) GetIsStatic() bool             { return true }
func (h *XInfoGroupsCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoGroupsCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoGroupsCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
