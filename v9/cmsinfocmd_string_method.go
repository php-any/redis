package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CMSInfoCmdStringMethod struct {
	source *v9src.CMSInfoCmd
}

func (h *CMSInfoCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *CMSInfoCmdStringMethod) GetName() string               { return "string" }
func (h *CMSInfoCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CMSInfoCmdStringMethod) GetIsStatic() bool             { return true }
func (h *CMSInfoCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CMSInfoCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CMSInfoCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
