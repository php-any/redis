package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type InfoCmdArgsMethod struct {
	source *v9src.InfoCmd
}

func (h *InfoCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *InfoCmdArgsMethod) GetName() string               { return "args" }
func (h *InfoCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *InfoCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *InfoCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *InfoCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *InfoCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
