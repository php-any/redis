package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringSliceInterfaceCmdArgsMethod struct {
	source *v9src.MapStringSliceInterfaceCmd
}

func (h *MapStringSliceInterfaceCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringSliceInterfaceCmdArgsMethod) GetName() string { return "args" }
func (h *MapStringSliceInterfaceCmdArgsMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *MapStringSliceInterfaceCmdArgsMethod) GetIsStatic() bool          { return true }
func (h *MapStringSliceInterfaceCmdArgsMethod) GetParams() []data.GetValue { return []data.GetValue{} }
func (h *MapStringSliceInterfaceCmdArgsMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *MapStringSliceInterfaceCmdArgsMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
