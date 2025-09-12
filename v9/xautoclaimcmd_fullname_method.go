package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XAutoClaimCmdFullNameMethod struct {
	source *v9src.XAutoClaimCmd
}

func (h *XAutoClaimCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *XAutoClaimCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *XAutoClaimCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XAutoClaimCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *XAutoClaimCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XAutoClaimCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XAutoClaimCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
