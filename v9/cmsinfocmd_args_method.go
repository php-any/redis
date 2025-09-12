package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CMSInfoCmdArgsMethod struct {
	source *v9src.CMSInfoCmd
}

func (h *CMSInfoCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *CMSInfoCmdArgsMethod) GetName() string               { return "args" }
func (h *CMSInfoCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CMSInfoCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *CMSInfoCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CMSInfoCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CMSInfoCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
