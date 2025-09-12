package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CommandsInfoCmdErrMethod struct {
	source *v9src.CommandsInfoCmd
}

func (h *CommandsInfoCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *CommandsInfoCmdErrMethod) GetName() string               { return "err" }
func (h *CommandsInfoCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CommandsInfoCmdErrMethod) GetIsStatic() bool             { return true }
func (h *CommandsInfoCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CommandsInfoCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CommandsInfoCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
