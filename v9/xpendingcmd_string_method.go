package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XPendingCmdStringMethod struct {
	source *v9src.XPendingCmd
}

func (h *XPendingCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *XPendingCmdStringMethod) GetName() string               { return "string" }
func (h *XPendingCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XPendingCmdStringMethod) GetIsStatic() bool             { return true }
func (h *XPendingCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XPendingCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XPendingCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
