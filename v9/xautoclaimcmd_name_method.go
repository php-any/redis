package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XAutoClaimCmdNameMethod struct {
	source *v9src.XAutoClaimCmd
}

func (h *XAutoClaimCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *XAutoClaimCmdNameMethod) GetName() string               { return "name" }
func (h *XAutoClaimCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XAutoClaimCmdNameMethod) GetIsStatic() bool             { return true }
func (h *XAutoClaimCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XAutoClaimCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XAutoClaimCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
