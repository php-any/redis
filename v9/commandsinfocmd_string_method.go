package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CommandsInfoCmdStringMethod struct {
	source *v9src.CommandsInfoCmd
}

func (h *CommandsInfoCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *CommandsInfoCmdStringMethod) GetName() string               { return "string" }
func (h *CommandsInfoCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CommandsInfoCmdStringMethod) GetIsStatic() bool             { return true }
func (h *CommandsInfoCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CommandsInfoCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CommandsInfoCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
