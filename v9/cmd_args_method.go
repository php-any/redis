package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdArgsMethod struct {
	source *v9src.Cmd
}

func (h *CmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *CmdArgsMethod) GetName() string               { return "args" }
func (h *CmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdArgsMethod) GetIsStatic() bool             { return true }
func (h *CmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
