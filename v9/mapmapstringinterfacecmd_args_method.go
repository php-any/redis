package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapMapStringInterfaceCmdArgsMethod struct {
	source *v9src.MapMapStringInterfaceCmd
}

func (h *MapMapStringInterfaceCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *MapMapStringInterfaceCmdArgsMethod) GetName() string               { return "args" }
func (h *MapMapStringInterfaceCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapMapStringInterfaceCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *MapMapStringInterfaceCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapMapStringInterfaceCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapMapStringInterfaceCmdArgsMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
