package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XPendingCmdNameMethod struct {
	source *v9src.XPendingCmd
}

func (h *XPendingCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *XPendingCmdNameMethod) GetName() string               { return "name" }
func (h *XPendingCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XPendingCmdNameMethod) GetIsStatic() bool             { return true }
func (h *XPendingCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XPendingCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XPendingCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
