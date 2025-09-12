package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CFInfoCmdArgsMethod struct {
	source *v9src.CFInfoCmd
}

func (h *CFInfoCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *CFInfoCmdArgsMethod) GetName() string               { return "args" }
func (h *CFInfoCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CFInfoCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *CFInfoCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CFInfoCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CFInfoCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
