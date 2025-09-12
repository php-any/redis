package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XPendingExtCmdNameMethod struct {
	source *v9src.XPendingExtCmd
}

func (h *XPendingExtCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *XPendingExtCmdNameMethod) GetName() string               { return "name" }
func (h *XPendingExtCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XPendingExtCmdNameMethod) GetIsStatic() bool             { return true }
func (h *XPendingExtCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XPendingExtCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XPendingExtCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
