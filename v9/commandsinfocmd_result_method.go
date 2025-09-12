package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CommandsInfoCmdResultMethod struct {
	source *v9src.CommandsInfoCmd
}

func (h *CommandsInfoCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CommandsInfoCmdResultMethod) GetName() string               { return "result" }
func (h *CommandsInfoCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CommandsInfoCmdResultMethod) GetIsStatic() bool             { return true }
func (h *CommandsInfoCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CommandsInfoCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CommandsInfoCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
