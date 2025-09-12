package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TopKInfoCmdArgsMethod struct {
	source *v9src.TopKInfoCmd
}

func (h *TopKInfoCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *TopKInfoCmdArgsMethod) GetName() string               { return "args" }
func (h *TopKInfoCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TopKInfoCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *TopKInfoCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TopKInfoCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TopKInfoCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
