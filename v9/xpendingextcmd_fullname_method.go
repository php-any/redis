package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XPendingExtCmdFullNameMethod struct {
	source *v9src.XPendingExtCmd
}

func (h *XPendingExtCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *XPendingExtCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *XPendingExtCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XPendingExtCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *XPendingExtCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XPendingExtCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XPendingExtCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
