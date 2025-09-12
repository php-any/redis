package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XAutoClaimJustIDCmdArgsMethod struct {
	source *v9src.XAutoClaimJustIDCmd
}

func (h *XAutoClaimJustIDCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *XAutoClaimJustIDCmdArgsMethod) GetName() string               { return "args" }
func (h *XAutoClaimJustIDCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XAutoClaimJustIDCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *XAutoClaimJustIDCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XAutoClaimJustIDCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XAutoClaimJustIDCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
