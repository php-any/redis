package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CMSInfoCmdValMethod struct {
	source *v9src.CMSInfoCmd
}

func (h *CMSInfoCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *CMSInfoCmdValMethod) GetName() string               { return "val" }
func (h *CMSInfoCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CMSInfoCmdValMethod) GetIsStatic() bool             { return true }
func (h *CMSInfoCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CMSInfoCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CMSInfoCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
