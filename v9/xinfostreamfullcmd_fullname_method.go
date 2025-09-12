package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoStreamFullCmdFullNameMethod struct {
	source *v9src.XInfoStreamFullCmd
}

func (h *XInfoStreamFullCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoStreamFullCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *XInfoStreamFullCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoStreamFullCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *XInfoStreamFullCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoStreamFullCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoStreamFullCmdFullNameMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
