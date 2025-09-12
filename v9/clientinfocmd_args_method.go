package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientInfoCmdArgsMethod struct {
	source *v9src.ClientInfoCmd
}

func (h *ClientInfoCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *ClientInfoCmdArgsMethod) GetName() string               { return "args" }
func (h *ClientInfoCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClientInfoCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *ClientInfoCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClientInfoCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClientInfoCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
