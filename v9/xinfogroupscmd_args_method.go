package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoGroupsCmdArgsMethod struct {
	source *v9src.XInfoGroupsCmd
}

func (h *XInfoGroupsCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoGroupsCmdArgsMethod) GetName() string               { return "args" }
func (h *XInfoGroupsCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoGroupsCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *XInfoGroupsCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoGroupsCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoGroupsCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
