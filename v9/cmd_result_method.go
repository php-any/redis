package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdResultMethod struct {
	source *v9src.Cmd
}

func (h *CmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CmdResultMethod) GetName() string               { return "result" }
func (h *CmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdResultMethod) GetIsStatic() bool             { return true }
func (h *CmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
