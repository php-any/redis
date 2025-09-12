package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XPendingExtCmdErrMethod struct {
	source *v9src.XPendingExtCmd
}

func (h *XPendingExtCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *XPendingExtCmdErrMethod) GetName() string               { return "err" }
func (h *XPendingExtCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XPendingExtCmdErrMethod) GetIsStatic() bool             { return true }
func (h *XPendingExtCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XPendingExtCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XPendingExtCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
