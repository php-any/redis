package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringSliceInterfaceCmdValMethod struct {
	source *v9src.MapStringSliceInterfaceCmd
}

func (h *MapStringSliceInterfaceCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringSliceInterfaceCmdValMethod) GetName() string            { return "val" }
func (h *MapStringSliceInterfaceCmdValMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *MapStringSliceInterfaceCmdValMethod) GetIsStatic() bool          { return true }
func (h *MapStringSliceInterfaceCmdValMethod) GetParams() []data.GetValue { return []data.GetValue{} }
func (h *MapStringSliceInterfaceCmdValMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *MapStringSliceInterfaceCmdValMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
