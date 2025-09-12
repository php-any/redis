package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XPendingExtCmdStringMethod struct {
	source *v9src.XPendingExtCmd
}

func (h *XPendingExtCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *XPendingExtCmdStringMethod) GetName() string               { return "string" }
func (h *XPendingExtCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XPendingExtCmdStringMethod) GetIsStatic() bool             { return true }
func (h *XPendingExtCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XPendingExtCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XPendingExtCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
