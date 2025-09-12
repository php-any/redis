package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CMSInfoCmdErrMethod struct {
	source *v9src.CMSInfoCmd
}

func (h *CMSInfoCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *CMSInfoCmdErrMethod) GetName() string               { return "err" }
func (h *CMSInfoCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CMSInfoCmdErrMethod) GetIsStatic() bool             { return true }
func (h *CMSInfoCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CMSInfoCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CMSInfoCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
