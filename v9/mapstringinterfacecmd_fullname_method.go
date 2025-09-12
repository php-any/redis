package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringInterfaceCmdFullNameMethod struct {
	source *v9src.MapStringInterfaceCmd
}

func (h *MapStringInterfaceCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringInterfaceCmdFullNameMethod) GetName() string            { return "fullName" }
func (h *MapStringInterfaceCmdFullNameMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *MapStringInterfaceCmdFullNameMethod) GetIsStatic() bool          { return true }
func (h *MapStringInterfaceCmdFullNameMethod) GetParams() []data.GetValue { return []data.GetValue{} }
func (h *MapStringInterfaceCmdFullNameMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *MapStringInterfaceCmdFullNameMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
