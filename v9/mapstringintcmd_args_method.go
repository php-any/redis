package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringIntCmdArgsMethod struct {
	source *v9src.MapStringIntCmd
}

func (h *MapStringIntCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringIntCmdArgsMethod) GetName() string               { return "args" }
func (h *MapStringIntCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringIntCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *MapStringIntCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringIntCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringIntCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
