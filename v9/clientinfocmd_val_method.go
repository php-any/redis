package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientInfoCmdValMethod struct {
	source *v9src.ClientInfoCmd
}

func (h *ClientInfoCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewClassValue(NewClientInfoClassFrom(ret0), ctx), nil
}

func (h *ClientInfoCmdValMethod) GetName() string               { return "val" }
func (h *ClientInfoCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClientInfoCmdValMethod) GetIsStatic() bool             { return true }
func (h *ClientInfoCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClientInfoCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClientInfoCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
