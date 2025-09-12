package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CMSInfoCmdNameMethod struct {
	source *v9src.CMSInfoCmd
}

func (h *CMSInfoCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *CMSInfoCmdNameMethod) GetName() string               { return "name" }
func (h *CMSInfoCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CMSInfoCmdNameMethod) GetIsStatic() bool             { return true }
func (h *CMSInfoCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CMSInfoCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CMSInfoCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
