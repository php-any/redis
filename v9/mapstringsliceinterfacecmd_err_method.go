package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringSliceInterfaceCmdErrMethod struct {
	source *v9src.MapStringSliceInterfaceCmd
}

func (h *MapStringSliceInterfaceCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringSliceInterfaceCmdErrMethod) GetName() string            { return "err" }
func (h *MapStringSliceInterfaceCmdErrMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *MapStringSliceInterfaceCmdErrMethod) GetIsStatic() bool          { return true }
func (h *MapStringSliceInterfaceCmdErrMethod) GetParams() []data.GetValue { return []data.GetValue{} }
func (h *MapStringSliceInterfaceCmdErrMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *MapStringSliceInterfaceCmdErrMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
