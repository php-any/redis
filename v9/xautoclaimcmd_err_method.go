package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XAutoClaimCmdErrMethod struct {
	source *v9src.XAutoClaimCmd
}

func (h *XAutoClaimCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *XAutoClaimCmdErrMethod) GetName() string               { return "err" }
func (h *XAutoClaimCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XAutoClaimCmdErrMethod) GetIsStatic() bool             { return true }
func (h *XAutoClaimCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XAutoClaimCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XAutoClaimCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
