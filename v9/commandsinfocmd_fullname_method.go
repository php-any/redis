package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CommandsInfoCmdFullNameMethod struct {
	source *v9src.CommandsInfoCmd
}

func (h *CommandsInfoCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *CommandsInfoCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *CommandsInfoCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CommandsInfoCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *CommandsInfoCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CommandsInfoCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CommandsInfoCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
