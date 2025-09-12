package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CommandsInfoCmdValMethod struct {
	source *v9src.CommandsInfoCmd
}

func (h *CommandsInfoCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *CommandsInfoCmdValMethod) GetName() string               { return "val" }
func (h *CommandsInfoCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CommandsInfoCmdValMethod) GetIsStatic() bool             { return true }
func (h *CommandsInfoCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CommandsInfoCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CommandsInfoCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
