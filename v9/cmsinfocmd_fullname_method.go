package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CMSInfoCmdFullNameMethod struct {
	source *v9src.CMSInfoCmd
}

func (h *CMSInfoCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *CMSInfoCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *CMSInfoCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CMSInfoCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *CMSInfoCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CMSInfoCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CMSInfoCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
