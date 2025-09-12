package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoStreamCmdValMethod struct {
	source *v9src.XInfoStreamCmd
}

func (h *XInfoStreamCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewClassValue(NewXInfoStreamClassFrom(ret0), ctx), nil
}

func (h *XInfoStreamCmdValMethod) GetName() string               { return "val" }
func (h *XInfoStreamCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoStreamCmdValMethod) GetIsStatic() bool             { return true }
func (h *XInfoStreamCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoStreamCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoStreamCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
