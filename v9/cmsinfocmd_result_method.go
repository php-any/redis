package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CMSInfoCmdResultMethod struct {
	source *v9src.CMSInfoCmd
}

func (h *CMSInfoCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CMSInfoCmdResultMethod) GetName() string               { return "result" }
func (h *CMSInfoCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CMSInfoCmdResultMethod) GetIsStatic() bool             { return true }
func (h *CMSInfoCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CMSInfoCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CMSInfoCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
