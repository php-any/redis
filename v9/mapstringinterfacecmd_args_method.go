package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringInterfaceCmdArgsMethod struct {
	source *v9src.MapStringInterfaceCmd
}

func (h *MapStringInterfaceCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringInterfaceCmdArgsMethod) GetName() string               { return "args" }
func (h *MapStringInterfaceCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringInterfaceCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *MapStringInterfaceCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringInterfaceCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringInterfaceCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
