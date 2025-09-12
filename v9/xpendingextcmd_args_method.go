package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XPendingExtCmdArgsMethod struct {
	source *v9src.XPendingExtCmd
}

func (h *XPendingExtCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *XPendingExtCmdArgsMethod) GetName() string               { return "args" }
func (h *XPendingExtCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XPendingExtCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *XPendingExtCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XPendingExtCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XPendingExtCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
