package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CommandsInfoCmdArgsMethod struct {
	source *v9src.CommandsInfoCmd
}

func (h *CommandsInfoCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *CommandsInfoCmdArgsMethod) GetName() string               { return "args" }
func (h *CommandsInfoCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CommandsInfoCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *CommandsInfoCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CommandsInfoCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CommandsInfoCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
