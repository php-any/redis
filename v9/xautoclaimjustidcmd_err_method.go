package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XAutoClaimJustIDCmdErrMethod struct {
	source *v9src.XAutoClaimJustIDCmd
}

func (h *XAutoClaimJustIDCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *XAutoClaimJustIDCmdErrMethod) GetName() string               { return "err" }
func (h *XAutoClaimJustIDCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XAutoClaimJustIDCmdErrMethod) GetIsStatic() bool             { return true }
func (h *XAutoClaimJustIDCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XAutoClaimJustIDCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XAutoClaimJustIDCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
