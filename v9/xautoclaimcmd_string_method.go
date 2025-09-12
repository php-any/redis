package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XAutoClaimCmdStringMethod struct {
	source *v9src.XAutoClaimCmd
}

func (h *XAutoClaimCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *XAutoClaimCmdStringMethod) GetName() string               { return "string" }
func (h *XAutoClaimCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XAutoClaimCmdStringMethod) GetIsStatic() bool             { return true }
func (h *XAutoClaimCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XAutoClaimCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XAutoClaimCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
