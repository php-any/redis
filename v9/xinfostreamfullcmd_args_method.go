package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoStreamFullCmdArgsMethod struct {
	source *v9src.XInfoStreamFullCmd
}

func (h *XInfoStreamFullCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoStreamFullCmdArgsMethod) GetName() string               { return "args" }
func (h *XInfoStreamFullCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoStreamFullCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *XInfoStreamFullCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoStreamFullCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoStreamFullCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
