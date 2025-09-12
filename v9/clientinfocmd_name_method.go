package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientInfoCmdNameMethod struct {
	source *v9src.ClientInfoCmd
}

func (h *ClientInfoCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *ClientInfoCmdNameMethod) GetName() string               { return "name" }
func (h *ClientInfoCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClientInfoCmdNameMethod) GetIsStatic() bool             { return true }
func (h *ClientInfoCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClientInfoCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClientInfoCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
