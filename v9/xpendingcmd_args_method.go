package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XPendingCmdArgsMethod struct {
	source *v9src.XPendingCmd
}

func (h *XPendingCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *XPendingCmdArgsMethod) GetName() string               { return "args" }
func (h *XPendingCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XPendingCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *XPendingCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XPendingCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XPendingCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
