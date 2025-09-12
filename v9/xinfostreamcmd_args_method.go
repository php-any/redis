package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoStreamCmdArgsMethod struct {
	source *v9src.XInfoStreamCmd
}

func (h *XInfoStreamCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoStreamCmdArgsMethod) GetName() string               { return "args" }
func (h *XInfoStreamCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoStreamCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *XInfoStreamCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoStreamCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoStreamCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
