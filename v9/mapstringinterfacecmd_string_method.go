package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringInterfaceCmdStringMethod struct {
	source *v9src.MapStringInterfaceCmd
}

func (h *MapStringInterfaceCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringInterfaceCmdStringMethod) GetName() string               { return "string" }
func (h *MapStringInterfaceCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringInterfaceCmdStringMethod) GetIsStatic() bool             { return true }
func (h *MapStringInterfaceCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringInterfaceCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringInterfaceCmdStringMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
