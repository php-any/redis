package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoStreamFullCmdValMethod struct {
	source *v9src.XInfoStreamFullCmd
}

func (h *XInfoStreamFullCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewClassValue(NewXInfoStreamFullClassFrom(ret0), ctx), nil
}

func (h *XInfoStreamFullCmdValMethod) GetName() string               { return "val" }
func (h *XInfoStreamFullCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoStreamFullCmdValMethod) GetIsStatic() bool             { return true }
func (h *XInfoStreamFullCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoStreamFullCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoStreamFullCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
