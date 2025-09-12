package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XAutoClaimJustIDCmdStringMethod struct {
	source *v9src.XAutoClaimJustIDCmd
}

func (h *XAutoClaimJustIDCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *XAutoClaimJustIDCmdStringMethod) GetName() string               { return "string" }
func (h *XAutoClaimJustIDCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XAutoClaimJustIDCmdStringMethod) GetIsStatic() bool             { return true }
func (h *XAutoClaimJustIDCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XAutoClaimJustIDCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XAutoClaimJustIDCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
