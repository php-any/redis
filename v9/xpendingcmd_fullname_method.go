package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XPendingCmdFullNameMethod struct {
	source *v9src.XPendingCmd
}

func (h *XPendingCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *XPendingCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *XPendingCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XPendingCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *XPendingCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XPendingCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XPendingCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
