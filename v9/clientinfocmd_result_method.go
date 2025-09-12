package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientInfoCmdResultMethod struct {
	source *v9src.ClientInfoCmd
}

func (h *ClientInfoCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *ClientInfoCmdResultMethod) GetName() string               { return "result" }
func (h *ClientInfoCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClientInfoCmdResultMethod) GetIsStatic() bool             { return true }
func (h *ClientInfoCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClientInfoCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClientInfoCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
