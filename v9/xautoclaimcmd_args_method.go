package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XAutoClaimCmdArgsMethod struct {
	source *v9src.XAutoClaimCmd
}

func (h *XAutoClaimCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *XAutoClaimCmdArgsMethod) GetName() string               { return "args" }
func (h *XAutoClaimCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XAutoClaimCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *XAutoClaimCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XAutoClaimCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XAutoClaimCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
