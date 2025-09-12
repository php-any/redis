package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CommandsInfoCmdNameMethod struct {
	source *v9src.CommandsInfoCmd
}

func (h *CommandsInfoCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *CommandsInfoCmdNameMethod) GetName() string               { return "name" }
func (h *CommandsInfoCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CommandsInfoCmdNameMethod) GetIsStatic() bool             { return true }
func (h *CommandsInfoCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CommandsInfoCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CommandsInfoCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
