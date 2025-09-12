package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringInterfaceCmdNameMethod struct {
	source *v9src.MapStringInterfaceCmd
}

func (h *MapStringInterfaceCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringInterfaceCmdNameMethod) GetName() string               { return "name" }
func (h *MapStringInterfaceCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringInterfaceCmdNameMethod) GetIsStatic() bool             { return true }
func (h *MapStringInterfaceCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringInterfaceCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringInterfaceCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
