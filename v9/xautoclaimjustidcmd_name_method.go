package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XAutoClaimJustIDCmdNameMethod struct {
	source *v9src.XAutoClaimJustIDCmd
}

func (h *XAutoClaimJustIDCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *XAutoClaimJustIDCmdNameMethod) GetName() string               { return "name" }
func (h *XAutoClaimJustIDCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XAutoClaimJustIDCmdNameMethod) GetIsStatic() bool             { return true }
func (h *XAutoClaimJustIDCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XAutoClaimJustIDCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XAutoClaimJustIDCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
