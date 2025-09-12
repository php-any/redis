package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoStreamFullCmdNameMethod struct {
	source *v9src.XInfoStreamFullCmd
}

func (h *XInfoStreamFullCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoStreamFullCmdNameMethod) GetName() string               { return "name" }
func (h *XInfoStreamFullCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoStreamFullCmdNameMethod) GetIsStatic() bool             { return true }
func (h *XInfoStreamFullCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoStreamFullCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoStreamFullCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
