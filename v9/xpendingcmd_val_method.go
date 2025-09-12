package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XPendingCmdValMethod struct {
	source *v9src.XPendingCmd
}

func (h *XPendingCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewClassValue(NewXPendingClassFrom(ret0), ctx), nil
}

func (h *XPendingCmdValMethod) GetName() string               { return "val" }
func (h *XPendingCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XPendingCmdValMethod) GetIsStatic() bool             { return true }
func (h *XPendingCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XPendingCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XPendingCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
