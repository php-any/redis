package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XAutoClaimJustIDCmdFullNameMethod struct {
	source *v9src.XAutoClaimJustIDCmd
}

func (h *XAutoClaimJustIDCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *XAutoClaimJustIDCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *XAutoClaimJustIDCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XAutoClaimJustIDCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *XAutoClaimJustIDCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XAutoClaimJustIDCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XAutoClaimJustIDCmdFullNameMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
