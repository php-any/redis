package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XPendingExtCmdValMethod struct {
	source *v9src.XPendingExtCmd
}

func (h *XPendingExtCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *XPendingExtCmdValMethod) GetName() string               { return "val" }
func (h *XPendingExtCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XPendingExtCmdValMethod) GetIsStatic() bool             { return true }
func (h *XPendingExtCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XPendingExtCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XPendingExtCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
